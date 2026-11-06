package pool

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moego/ojson"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/httpwire"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/api/handlers"
)

// captureLimit bounds what one request or reply may buffer. Longer bodies are kept truncated.
const captureLimit = 64 << 20

type capped struct{ data []byte }

func keep[T string | []byte](c *capped, data T) {
	if room := captureLimit - len(c.data); room > 0 {
		c.data = append(c.data, data[:min(len(data), room)]...)
	}
}

type teeBody struct {
	io.ReadCloser
	capped
}

func (b *teeBody) Read(data []byte) (int, error) {
	n, err := b.ReadCloser.Read(data)
	keep(&b.capped, data[:n])
	return n, err
}

type teeWriter struct {
	gin.ResponseWriter
	capped
}

func (w *teeWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	keep(&w.capped, data[:n])
	return n, err
}

func (w *teeWriter) WriteString(data string) (int, error) {
	n, err := w.ResponseWriter.WriteString(data)
	keep(&w.capped, data[:n])
	return n, err
}

func (w *teeWriter) FlushError() error { return httpwire.FlushResponse(w.ResponseWriter) }

func (w *teeWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// promptFormat names the client protocol of an inference route, or returns false for other routes.
func promptFormat(r *http.Request) (format, model string, ok bool) {
	path := r.URL.Path
	if r.Method == http.MethodGet {
		return "responses", "", strings.HasSuffix(path, "/responses") && websocket.IsWebSocketUpgrade(r)
	}
	if r.Method != http.MethodPost {
		return "", "", false
	}
	switch {
	case path == "/v1/messages":
		return "claude", "", true
	case path == "/v1/chat/completions":
		return "openai", "", true
	case strings.HasSuffix(path, "/responses") || strings.HasSuffix(path, "/responses/compact"):
		return "responses", "", true
	case strings.HasPrefix(path, "/v1beta/models/"):
		model, action, found := strings.Cut(strings.TrimPrefix(path, "/v1beta/models/"), ":")
		return "gemini", model, found && (action == "generateContent" || action == "streamGenerateContent")
	case path == "/v1beta/interactions" || path == "/v1/completions":
		return "raw", "", true
	}
	return "", "", false
}

// promptClient identifies the member the way usage tracking does, or returns "" before authentication.
func promptClient(c *gin.Context) string {
	principal := c.GetString("userApiKey")
	if principal == "" {
		return ""
	}
	return memberID(principal, c.GetString("accessProvider"))
}

// CaptureMiddleware copies each inference request and its reply for the prompt log. It only buffers. Parsing and
// storage happen on the log's worker, and the request and response pass through unchanged.
func (p *Pool) CaptureMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		format, model, ok := promptFormat(c.Request)
		if !ok {
			c.Next()
			return
		}
		x := &exchange{at: time.Now(), format: format, model: model, header: c.Request.Header.Clone()}
		if c.Request.Method == http.MethodGet {
			socket := &socketCapture{log: p.prompts, c: c, base: *x}
			c.Set(handlers.WebsocketTapContextKey, socket.tap)
			c.Next()
			socket.close()
			return
		}
		body := &teeBody{ReadCloser: c.Request.Body, capped: capped{make([]byte, 0, min(max(c.Request.ContentLength, 0), captureLimit))}}
		c.Request.Body = body
		writer := &teeWriter{ResponseWriter: c.Writer, capped: capped{make([]byte, 0, 32<<10)}}
		c.Writer = writer
		c.Next()
		c.Writer = writer.ResponseWriter
		if x.client = promptClient(c); x.client == "" {
			return
		}
		x.status = writer.Status()
		x.request = body.data
		x.reply, x.replyEncoding = writer.data, writer.Header().Get("Content-Encoding")
		p.prompts.enqueue(x)
	}
}

// socketCapture turns a Responses websocket's traffic into one exchange per response.create.
type socketCapture struct {
	log    *promptLog
	c      *gin.Context
	base   exchange
	mu     sync.Mutex
	turn   *exchange
	kept   int
	closed bool
}

func (s *socketCapture) tap(event string, payload []byte) {
	kind := ojson.GetBytesNoCopy(payload, "type").String()
	switch {
	case event == "request" && kind == "response.create":
		s.mu.Lock()
		defer s.mu.Unlock()
		s.finish()
		turn := s.base
		turn.at, turn.request, turn.events = time.Now(), bytes.Clone(payload[:min(len(payload), captureLimit)]), [][]byte{}
		s.turn, s.kept = &turn, len(turn.request)
	case event == "response" && (kind == "response.output_item.done" || kind == "response.completed" || kind == "response.incomplete" || kind == "response.failed" || kind == "error"):
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.turn == nil {
			return
		}
		if s.kept += len(payload); s.kept <= captureLimit {
			s.turn.events = append(s.turn.events, bytes.Clone(payload))
		}
		switch kind {
		case "response.output_item.done":
			return
		case "response.failed":
			s.turn.status = http.StatusBadGateway
		case "error":
			s.turn.status = int(ojson.GetBytesNoCopy(payload, "status").Int())
			if s.turn.status < 400 {
				s.turn.status = http.StatusInternalServerError
			}
		default:
			s.turn.status = http.StatusOK
		}
		s.finish()
	}
}

// finish queues the open turn. The member is read per turn because websocket turns may authenticate on their own.
func (s *socketCapture) finish() {
	if s.turn == nil || s.closed {
		return
	}
	if s.turn.client = promptClient(s.c); s.turn.client != "" {
		s.log.enqueue(s.turn)
	}
	s.turn = nil
}

// close keeps a turn cut short by a disconnect and ignores events after the handler returns, when Gin may reuse
// the context.
func (s *socketCapture) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finish()
	s.closed = true
}
