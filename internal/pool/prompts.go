package pool

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/klauspost/compress/zstd"
	log "github.com/sirupsen/logrus"
)

// The prompt log keeps what each member sent and received. Content is stored once per distinct message, system
// prompt, tool or image, compressed and addressed by hash, and each turn lists only the messages its conversation
// had not sent before.

type hash [16]byte

func blobHash(data []byte) hash {
	sum := sha256.Sum256(data)
	return hash(sum[:16])
}

// exchange is one captured request and its reply, before parsing.
type exchange struct {
	at      time.Time
	client  string
	format  string
	model   string
	status  int
	header  http.Header
	request []byte
	reply   []byte
	// replyEncoding is the reply's Content-Encoding. The request's is read from header, copied before the handler
	// decodes the body and removes it.
	replyEncoding string
	// events holds a websocket turn's output events in place of an HTTP reply body.
	events [][]byte
}

func (x *exchange) size() int64 {
	size := len(x.request) + len(x.reply)
	for _, event := range x.events {
		size += len(event)
	}
	return int64(size)
}

// queueBudget bounds the bytes of exchanges waiting to be stored.
const queueBudget = 256 << 20

type promptLog struct {
	db     *sql.DB
	queue  chan *exchange
	queued atomic.Int64
	// stop closes once the API server has stopped, so no request can still be finishing.
	stop    chan struct{}
	encoder *zstd.Encoder
	decoder *zstd.Decoder
	// summaries caches each conversation's list entry for the viewer until it gains turns.
	summaryMu sync.Mutex
	summaries map[int64]promptSummary
	// indexMu keeps the writer and the startup catch-up from indexing the same turns twice.
	indexMu sync.Mutex
}

func promptLogPath(database string) string {
	return filepath.Join(filepath.Dir(database), "prompts.sqlite")
}

func openPromptLog(path string) (*promptLog, error) {
	dsn := (&url.URL{Scheme: "file", Path: path}).String() + "?_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS blobs (hash BLOB PRIMARY KEY, data BLOB NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS conversations (id INTEGER PRIMARY KEY, client TEXT NOT NULL, session TEXT NOT NULL, model TEXT NOT NULL, turns INTEGER NOT NULL, updated INTEGER NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS conversations_client ON conversations (client, updated)`,
		`CREATE INDEX IF NOT EXISTS conversations_session ON conversations (client, session) WHERE session != ''`,
		// base is the earlier turn whose messages this turn continues, root the first turn of that chain, messages the
		// hashes of the messages added since base, count the full message count and head a hash over all of them.
		`CREATE TABLE IF NOT EXISTS turns (id INTEGER PRIMARY KEY, conversation INTEGER NOT NULL, root INTEGER, base INTEGER, at INTEGER NOT NULL, model TEXT NOT NULL, format TEXT NOT NULL, status INTEGER NOT NULL, system BLOB, tools BLOB, messages BLOB NOT NULL, count INTEGER NOT NULL, head BLOB, reply BLOB, response TEXT)`,
		`CREATE INDEX IF NOT EXISTS turns_conversation ON turns (conversation)`,
		`CREATE INDEX IF NOT EXISTS turns_head ON turns (head) WHERE head IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS turns_response ON turns (response) WHERE response IS NOT NULL`,
		// search holds the user and assistant text the viewer shows, and indexed the last turn it covers per conversation.
		`CREATE VIRTUAL TABLE IF NOT EXISTS search USING fts5 (text, conversation UNINDEXED, tokenize = 'porter')`,
		`CREATE TABLE IF NOT EXISTS indexed (conversation INTEGER PRIMARY KEY, turn INTEGER NOT NULL)`,
	} {
		if _, err = db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("initialize prompt log: %w", err)
		}
	}
	encoder, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression), zstd.WithEncoderConcurrency(1))
	if err != nil {
		db.Close()
		return nil, err
	}
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(1<<30))
	if err != nil {
		db.Close()
		return nil, err
	}
	return &promptLog{db: db, queue: make(chan *exchange, 64), stop: make(chan struct{}), encoder: encoder, decoder: decoder, summaries: map[int64]promptSummary{}}, nil
}

func (l *promptLog) close() error {
	l.decoder.Close()
	return errors.Join(l.encoder.Close(), l.db.Close())
}

// enqueue never blocks a request. A full queue drops the exchange.
func (l *promptLog) enqueue(x *exchange) {
	size := x.size()
	if l.queued.Add(size) <= queueBudget {
		select {
		case l.queue <- x:
			return
		default:
		}
	}
	l.queued.Add(-size)
	log.Warn("prompt log queue is full, dropping an entry")
}

func (l *promptLog) run(index func(conversation int64) error) {
	for {
		select {
		case x := <-l.queue:
			l.handle(x, index)
		case <-l.stop:
			for len(l.queue) > 0 {
				l.handle(<-l.queue, index)
			}
			return
		}
	}
}

func (l *promptLog) handle(x *exchange, index func(conversation int64) error) {
	conversation, err := l.store(x)
	if err == nil {
		err = index(conversation)
	}
	if err != nil {
		log.WithError(err).Warn("could not update the prompt log")
	}
	l.queued.Add(-x.size())
}

func (l *promptLog) blob(key []byte) ([]byte, error) {
	var data []byte
	if err := l.db.QueryRow(`SELECT data FROM blobs WHERE hash = ?`, key).Scan(&data); err != nil {
		return nil, err
	}
	return l.decoder.DecodeAll(data, nil)
}

func nullable[T comparable](value T) any {
	var zero T
	if value == zero {
		return nil
	}
	return value
}

func (l *promptLog) store(x *exchange) (int64, error) {
	e := parseExchange(x)
	hashes := make([]hash, len(e.messages))
	for i, message := range e.messages {
		hashes[i] = blobHash(message)
	}
	tx, err := l.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var base, conversation, root int64
	var seed hash
	// offset counts the messages before this request's list, when it continues a stored response by ID.
	// skip counts the leading messages of this request's list that base already holds.
	offset, skip := 0, 0
	if e.previous != "" {
		var head []byte
		err = tx.QueryRow(`SELECT t.id, t.conversation, COALESCE(t.root, t.id), t.count, t.head FROM turns t JOIN conversations c ON c.id = t.conversation WHERE t.response = ? AND c.client = ? ORDER BY t.id DESC LIMIT 1`,
			e.previous, x.client).Scan(&base, &conversation, &root, &offset, &head)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		copy(seed[:], head)
	}
	heads := make([]hash, len(hashes))
	previous := seed
	for i, item := range hashes {
		heads[i] = blobHash(append(previous[:], item[:]...))
		previous = heads[i]
	}
	// The longest earlier message list from this member that this one extends, within the same client session.
	for i := len(heads) - 1; base == 0 && i >= 0; i-- {
		err = tx.QueryRow(`SELECT t.id, t.conversation, COALESCE(t.root, t.id) FROM turns t JOIN conversations c ON c.id = t.conversation WHERE t.head = ? AND c.client = ? AND (c.session = '' OR ? = '' OR c.session = ?) ORDER BY t.id DESC LIMIT 1`,
			heads[i][:], x.client, e.session, e.session).Scan(&base, &conversation, &root)
		if err == nil {
			skip = i + 1
		} else if !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	if base == 0 && e.session != "" {
		err = tx.QueryRow(`SELECT id FROM conversations WHERE client = ? AND session = ? ORDER BY updated DESC LIMIT 1`, x.client, e.session).Scan(&conversation)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}

	stored := func(key hash) (bool, error) {
		var found int
		errFound := tx.QueryRow(`SELECT 1 FROM blobs WHERE hash = ?`, key[:]).Scan(&found)
		if errors.Is(errFound, sql.ErrNoRows) {
			return false, nil
		}
		return errFound == nil, errFound
	}
	put := func(key hash, data []byte) error {
		if found, errFound := stored(key); found || errFound != nil {
			return errFound
		}
		_, errInsert := tx.Exec(`INSERT INTO blobs VALUES (?, ?)`, key[:], l.encoder.EncodeAll(data, nil))
		return errInsert
	}
	// A list blob holds the hashes of its parts, so a changed tool or system block stores only that block. A stored
	// list implies its parts are stored.
	list := func(parts [][]byte) ([]byte, error) {
		if len(parts) == 0 {
			return nil, nil
		}
		joined := make([]byte, 0, len(parts)*len(hash{}))
		for _, part := range parts {
			key := blobHash(part)
			joined = append(joined, key[:]...)
		}
		key := blobHash(joined)
		if found, errFound := stored(key); found || errFound != nil {
			return key[:], errFound
		}
		for i, part := range parts {
			if errPut := put(hash(joined[i*len(hash{}):(i+1)*len(hash{})]), part); errPut != nil {
				return nil, errPut
			}
		}
		return key[:], put(key, joined)
	}
	system, err := list(e.system)
	if err != nil {
		return 0, err
	}
	tools, err := list(e.tools)
	if err != nil {
		return 0, err
	}
	delta := make([]byte, 0, (len(hashes)-skip)*len(hash{}))
	for i := skip; i < len(hashes); i++ {
		if err = put(hashes[i], e.messages[i]); err != nil {
			return 0, err
		}
		delta = append(delta, hashes[i][:]...)
	}
	for key, data := range e.blobs {
		if err = put(key, data); err != nil {
			return 0, err
		}
	}
	var reply []byte
	if len(e.reply) > 0 {
		key := blobHash(e.reply)
		if err = put(key, e.reply); err != nil {
			return 0, err
		}
		reply = key[:]
	}
	var head []byte
	if len(heads) > 0 {
		head = heads[len(heads)-1][:]
	} else if base != 0 && offset > 0 {
		head = seed[:]
	}
	at := x.at.UnixMilli()
	if conversation == 0 {
		result, errInsert := tx.Exec(`INSERT INTO conversations (client, session, model, turns, updated) VALUES (?, ?, ?, 1, ?)`,
			x.client, e.session, e.model, at)
		if errInsert != nil {
			return 0, errInsert
		}
		if conversation, err = result.LastInsertId(); err != nil {
			return 0, err
		}
	} else {
		// Side requests that start their own message list, such as title generation, keep the conversation's model.
		_, err = tx.Exec(`UPDATE conversations SET turns = turns + 1, updated = MAX(updated, ?),
			model = CASE WHEN ? OR model = '' THEN ? ELSE model END,
			session = CASE WHEN session = '' THEN ? ELSE session END WHERE id = ?`,
			at, base != 0, e.model, e.session, conversation)
		if err != nil {
			return 0, err
		}
	}
	_, err = tx.Exec(`INSERT INTO turns (conversation, root, base, at, model, format, status, system, tools, messages, count, head, reply, response) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		conversation, nullable(root), nullable(base), at, e.model, e.format, x.status, system, tools, delta, offset+len(hashes), head, reply, nullable(e.response))
	if err != nil {
		return 0, err
	}
	return conversation, tx.Commit()
}
