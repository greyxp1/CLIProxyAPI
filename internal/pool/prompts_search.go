package pool

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// The owner's agents search and read every member's conversations from the prompt log, grouped and cleaned as the
// viewer shows them, so earlier threads stay reachable while their hosts are offline.

// index adds the user and assistant text of a conversation's turns that are not indexed yet.
func (p *Pool) index(conversation int64) error {
	p.prompts.indexMu.Lock()
	defer p.prompts.indexMu.Unlock()
	db := p.prompts.db
	var after int64
	if err := db.QueryRow(`SELECT turn FROM indexed WHERE conversation = ?`, conversation).Scan(&after); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var last sql.NullInt64
	var count int
	if err := db.QueryRow(`SELECT MAX(id), COUNT(*) FROM turns WHERE conversation = ? AND id > ?`, conversation, after).Scan(&last, &count); err != nil || count == 0 {
		return err
	}
	// Walking from the last indexed turn reads the new turns as the viewer's next page would.
	out, _, err := p.walk(conversation, after, count)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range out.items {
		if (item.Kind == "user" || item.Kind == "assistant") && strings.TrimSpace(item.Text) != "" {
			if _, err = tx.Exec(`INSERT INTO search (text, conversation) VALUES (?, ?)`, item.Text, conversation); err != nil {
				return err
			}
		}
	}
	if _, err = tx.Exec(`INSERT INTO indexed VALUES (?, ?) ON CONFLICT (conversation) DO UPDATE SET turn = excluded.turn`, conversation, last.Int64); err != nil {
		return err
	}
	return tx.Commit()
}

// indexAll catches the index up with every conversation, including history stored before the index existed.
func (p *Pool) indexAll(ctx context.Context) {
	started := time.Now()
	var ids []int64
	err := eachRow(ctx, p.prompts.db, `SELECT t.conversation FROM turns t LEFT JOIN indexed i ON i.conversation = t.conversation
		GROUP BY t.conversation HAVING MAX(t.id) > IFNULL(MAX(i.turn), 0) ORDER BY t.conversation`, func(rows *sql.Rows) error {
		var id int64
		err := rows.Scan(&id)
		ids = append(ids, id)
		return err
	})
	if err != nil {
		log.WithError(err).Warn("could not index the prompt log")
		return
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		if err = p.index(id); err != nil {
			log.WithError(err).Warnf("could not index prompt log conversation %d", id)
		}
	}
	log.Infof("prompt log search index is up to date after %s", time.Since(started).Round(time.Millisecond))
}

// memberThreads groups each member's conversations as the viewer does and names the member of every top-level thread.
func (p *Pool) memberThreads(ctx context.Context) ([]*shownConversation, map[*shownConversation]string, error) {
	names, err := p.clientNames(ctx)
	if err != nil {
		return nil, nil, err
	}
	var members []string
	err = eachRow(ctx, p.prompts.db, `SELECT DISTINCT client FROM conversations`, func(rows *sql.Rows) error {
		var member string
		errScan := rows.Scan(&member)
		members = append(members, member)
		return errScan
	})
	if err != nil {
		return nil, nil, err
	}
	var roots []*shownConversation
	owners := make(map[*shownConversation]string)
	for _, member := range members {
		found, errThreads := p.threads(member)
		if errThreads != nil {
			return nil, nil, errThreads
		}
		for _, root := range found {
			owners[root] = cmp.Or(names[member], member)
		}
		roots = append(roots, found...)
	}
	return roots, owners, nil
}

// rootsByConversation maps every conversation in the threads to its top-level thread.
func rootsByConversation(roots []*shownConversation) map[int64]*shownConversation {
	found := make(map[int64]*shownConversation)
	var add func(root, item *shownConversation)
	add = func(root, item *shownConversation) {
		found[item.ID] = root
		for _, child := range item.Children {
			add(root, child)
		}
	}
	for _, root := range roots {
		add(root, root)
	}
	return found
}

type threadHit struct {
	ID int64 `json:"id"`
	// Match is the child thread that matched, when it is not the thread itself.
	Match   int64  `json:"match,omitempty"`
	Member  string `json:"member"`
	Title   string `json:"title"`
	App     string `json:"app"`
	Model   string `json:"model"`
	Project string `json:"project,omitempty"`
	Updated string `json:"updated"`
	Snippet string `json:"snippet"`
}

// searchThreads finds the threads containing every word and quoted phrase of q, best match first, a page at a time.
func (p *Pool) searchThreads(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	// Quoting every term keeps FTS5 operators and punctuation in q from being read as query syntax.
	var terms []string
	for i, part := range strings.Split(query.Get("q"), `"`) {
		if i%2 == 1 {
			if words := strings.Fields(part); len(words) > 0 {
				terms = append(terms, `"`+strings.Join(words, " ")+`"`)
			}
			continue
		}
		for _, word := range strings.Fields(part) {
			terms = append(terms, `"`+word+`"`)
		}
	}
	offset := 0
	var errOffset error
	if cursor := query.Get("cursor"); cursor != "" {
		offset, errOffset = strconv.Atoi(cursor)
	}
	if len(terms) == 0 || errOffset != nil || offset < 0 {
		jsonReply(w, 400, map[string]string{"error": "Invalid request"})
		return
	}
	roots, owners, err := p.memberThreads(r.Context())
	if err != nil {
		jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"})
		return
	}
	rootOf := rootsByConversation(roots)
	rows, err := p.prompts.db.Query(`SELECT conversation, snippet(search, 0, '**', '**', '…', 16) FROM search
		WHERE search MATCH ? ORDER BY rank`, strings.Join(terms, " "))
	if err != nil {
		jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"})
		return
	}
	const page = 20
	hits := make([]threadHit, 0, page+1)
	seen := make(map[*shownConversation]bool)
	skipped := 0
	for len(hits) <= page && rows.Next() {
		var conversation int64
		var snippet string
		if err = rows.Scan(&conversation, &snippet); err != nil {
			break
		}
		root := rootOf[conversation]
		if root == nil || seen[root] {
			continue
		}
		seen[root] = true
		if skipped < offset {
			skipped++
			continue
		}
		hit := threadHit{ID: root.ID, Member: owners[root], Title: root.Title, App: root.App, Model: root.Model, Project: root.Project, Updated: time.UnixMilli(root.Updated).Format(time.RFC3339), Snippet: snippet}
		if conversation != root.ID {
			hit.Match = conversation
		}
		hits = append(hits, hit)
	}
	if err = errors.Join(err, rows.Err(), rows.Close()); err != nil {
		jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"})
		return
	}
	next := ""
	if len(hits) > page {
		hits = hits[:page]
		next = strconv.Itoa(offset + page)
	}
	jsonReply(w, 200, map[string]any{"threads": hits, "next": next})
}

// readBudget bounds the Markdown one read returns. An item longer than half of it is cut.
const readBudget = 32 << 10

// readThread returns a thread as Markdown: what the user and the assistant wrote, each group of
// steps between them as one line, and its child threads. A cursor continues a thread too long for one read.
func (p *Pool) readThread(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	id, errID := strconv.ParseInt(query.Get("id"), 10, 64)
	after, skip := int64(0), 0
	var errAfter, errSkip error
	cursor := query.Get("cursor")
	if cursor != "" {
		turn, item, _ := strings.Cut(cursor, "-")
		after, errAfter = strconv.ParseInt(turn, 10, 64)
		skip, errSkip = strconv.Atoi(item)
	}
	if errID != nil || errAfter != nil || errSkip != nil || skip < 0 {
		jsonReply(w, 400, map[string]string{"error": "Invalid request"})
		return
	}
	unavailable := func() { jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"}) }
	notFound := func() { jsonReply(w, 404, map[string]string{"error": "Not found"}) }
	var member string
	var turns int64
	err := p.prompts.db.QueryRowContext(r.Context(), `SELECT client, turns FROM conversations WHERE id = ?`, id).Scan(&member, &turns)
	if errors.Is(err, sql.ErrNoRows) {
		notFound()
		return
	} else if err != nil {
		unavailable()
		return
	}
	var b strings.Builder
	if cursor != "" {
		// Threads list every conversation that is not auxiliary, so a continued read needs no tree.
		summary, errSummary := p.summary(id, turns)
		if errSummary != nil {
			unavailable()
			return
		}
		if summary.auxiliary {
			notFound()
			return
		}
	} else {
		roots, errThreads := p.threads(member)
		if errThreads != nil {
			unavailable()
			return
		}
		thread := rootsByConversation(roots)[id]
		if thread == nil {
			notFound()
			return
		}
		var find func(items []*shownConversation)
		find = func(items []*shownConversation) {
			for _, item := range items {
				if item.ID == id {
					thread = item
				}
				find(item.Children)
			}
		}
		find(thread.Children)
		var name string
		if errName := p.db.QueryRowContext(r.Context(), `SELECT name FROM clients WHERE client = ?`, member).Scan(&name); errName != nil && !errors.Is(errName, sql.ErrNoRows) {
			unavailable()
			return
		}
		fmt.Fprintf(&b, "# %s\n\n%s, %s, %s", thread.Title, cmp.Or(name, member), thread.App, thread.Model)
		if thread.Project != "" {
			fmt.Fprintf(&b, ", project %s", thread.Project)
		}
		fmt.Fprintf(&b, ", updated %s\n\n", time.UnixMilli(thread.Updated).Format(time.RFC3339))
		if len(thread.Children) > 0 {
			b.WriteString("Child threads:\n")
			for _, child := range thread.Children {
				fmt.Fprintf(&b, "- %d: %s", child.ID, child.Title)
				if child.Earlier {
					b.WriteString(" (earlier session)")
				}
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}
	var steps []string
	counts := make(map[string]int)
	flush := func() {
		if len(steps) == 0 {
			return
		}
		for i, verb := range steps {
			steps[i] = verb + " " + strconv.Itoa(counts[verb])
		}
		fmt.Fprintf(&b, "_Steps: %s_\n\n", strings.Join(steps, ", "))
		steps, counts = nil, make(map[string]int)
	}
	text := func(heading string, item transcriptItem) {
		flush()
		body := item.Text
		if len(body) > readBudget/2 {
			body = strings.ToValidUTF8(body[:readBudget/2], "") + "\n\n[cut]"
		}
		if len(item.Images) > 0 {
			body = strings.TrimSpace(body + "\n\n[" + strconv.Itoa(len(item.Images)) + " image(s)]")
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", heading, body)
	}
	next := ""
read:
	for {
		out, more, errWalk := p.walk(id, after, 20)
		if errWalk != nil {
			unavailable()
			return
		}
		for i := skip; i < len(out.items); i++ {
			if b.Len() >= readBudget {
				next = strconv.FormatInt(after, 10) + "-" + strconv.Itoa(i)
				break read
			}
			item := out.items[i]
			switch item.Kind {
			case "user":
				heading := "User"
				if item.From != "" {
					heading = item.From
				}
				text(heading, item)
			case "assistant":
				text("Assistant", item)
			case "work", "error":
				verb := item.Verb
				if item.Kind == "error" {
					verb = "Failed request"
				}
				if counts[verb] == 0 {
					steps = append(steps, verb)
				}
				counts[verb]++
			}
		}
		skip = 0
		if more == "" {
			break
		}
		if after, err = strconv.ParseInt(more, 10, 64); err != nil {
			unavailable()
			return
		}
	}
	flush()
	if next != "" {
		fmt.Fprintf(&b, "_More with cursor=%s_\n", next)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}
