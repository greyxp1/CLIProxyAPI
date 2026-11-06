package pool

import (
	"bytes"
	"encoding/hex"
	"strings"

	"github.com/MoeForge/moego/base64"
	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/api/middleware"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/session"
)

// promptEntry is an exchange reduced to the parts the log stores. Formats name the client protocol: claude,
// openai (chat completions), responses, gemini, or raw for bodies kept whole.
type promptEntry struct {
	format, model, session string
	// previous is the Responses previous_response_id, response the ID of this reply.
	previous, response      string
	system, tools, messages [][]byte
	reply                   []byte
	blobs                   map[hash][]byte
}

func parseExchange(x *exchange) promptEntry {
	e := promptEntry{format: x.format, model: x.model, blobs: map[hash][]byte{}}
	body := middleware.DecodeCapturedBody(x.request, x.header.Get("Content-Encoding"), captureLimit)
	if e.format != "raw" && !e.parseRequest(body) {
		e = promptEntry{format: "raw", model: x.model, blobs: map[hash][]byte{}}
	}
	if e.format == "raw" {
		e.messages = [][]byte{body}
		if e.model == "" {
			e.model = ojson.GetBytes(body, "model").String()
		}
	}
	if info, ok := session.ExtractSessionInfo(x.header, body, nil); ok {
		e.session = info.SessionID
	}
	e.parseReply(x)
	return e
}

func (e *promptEntry) parseRequest(body []byte) bool {
	root := ojson.ParseBytes(body)
	if !root.IsObject() {
		return false
	}
	if e.model == "" {
		e.model = root.Get("model").String()
	}
	switch e.format {
	case "claude":
		e.system = e.parts(root.Get("system"))
		e.tools = e.parts(root.Get("tools"))
		e.messages = e.parts(root.Get("messages"))
		for i, message := range e.messages {
			e.messages[i] = singleText(message)
		}
		return root.Get("messages").IsArray()
	case "openai":
		e.tools = e.parts(root.Get("tools"))
		e.messages = e.parts(root.Get("messages"))
		return root.Get("messages").IsArray()
	case "responses":
		if instructions := root.Get("instructions"); instructions.String() != "" {
			e.system = e.parts(instructions)
		}
		e.tools = e.parts(root.Get("tools"))
		e.previous = root.Get("previous_response_id").String()
		input := root.Get("input")
		if input.Type == ojson.String {
			message := ojson.NewDocString(`{"role":"user","content":""}`)
			if err := message.Set("content", input.String()); err != nil {
				return false
			}
			e.messages = [][]byte{message.Bytes()}
			return true
		}
		e.messages = e.parts(input)
		return input.IsArray() || e.previous != ""
	case "gemini":
		system := root.Get("systemInstruction")
		if !system.Exists() {
			system = root.Get("system_instruction")
		}
		e.system = e.parts(system)
		e.tools = e.parts(root.Get("tools"))
		e.messages = e.parts(root.Get("contents"))
		return root.Get("contents").IsArray()
	}
	return false
}

// parts canonicalizes each element of an array, or a lone value such as a system string.
func (e *promptEntry) parts(value ojson.Result) [][]byte {
	if !value.Exists() || value.Type == ojson.Null {
		return nil
	}
	if !value.IsArray() {
		return [][]byte{e.canonical(value.Raw)}
	}
	items := value.Array()
	out := make([][]byte, len(items))
	for i, item := range items {
		out[i] = e.canonical(item.Raw)
	}
	return out
}

// singleText stores a Claude message whose content is one plain text block as a string. Claude Code's agent SDK
// sends the newest message as a block and replays it as a string, so both forms must hash alike to chain turns.
func singleText(message []byte) []byte {
	content := ojson.GetBytes(message, "content")
	if !content.IsArray() {
		return message
	}
	blocks := content.Array()
	if len(blocks) != 1 || blocks[0].Get("type").String() != "text" {
		return message
	}
	keys := 0
	blocks[0].ForEach(func(_, _ ojson.Result) bool {
		keys++
		return true
	})
	if keys != 2 {
		return message
	}
	doc := ojson.NewDoc(message)
	if err := doc.Set("content", blocks[0].Get("text").String()); err != nil {
		return message
	}
	return doc.Bytes()
}

type edit struct{ path, value string }

var canonicalMarkers = []string{`"cache_control"`, `"encrypted_content"`, `"signature"`, `"thoughtSignature"`, `"thought_signature"`, `;base64,`, `"data"`, `"result"`}

// canonical drops what only the provider reads, such as cache markers that move every turn and opaque reasoning
// signatures, and replaces inline images with references, so repeated content hashes alike and images are stored once.
func (e *promptEntry) canonical(raw string) []byte {
	marked := false
	for _, marker := range canonicalMarkers {
		if strings.Contains(raw, marker) {
			marked = true
			break
		}
	}
	if !marked {
		return []byte(raw)
	}
	var edits []edit
	e.collect(ojson.Parse(raw), "", &edits)
	if len(edits) == 0 {
		return []byte(raw)
	}
	doc := ojson.NewDocString(raw)
	for _, change := range edits {
		var err error
		if change.value == "" {
			err = doc.Delete(change.path)
		} else {
			err = doc.Set(change.path, change.value)
		}
		if err != nil {
			return []byte(raw)
		}
	}
	return doc.Bytes()
}

func (e *promptEntry) collect(value ojson.Result, path string, edits *[]edit) {
	if !value.IsObject() && !value.IsArray() {
		return
	}
	object := value.IsObject()
	kind := ""
	if object {
		kind = value.Get("type").String()
	}
	value.ForEach(func(key, item ojson.Result) bool {
		name := key.String()
		at := ojson.Escape(name)
		if path != "" {
			at = path + "." + at
		}
		switch {
		case object && (name == "cache_control" || name == "encrypted_content" || name == "thoughtSignature" || name == "thought_signature" || name == "signature" && kind == "thinking"):
			*edits = append(*edits, edit{path: at})
		case item.Type == ojson.String:
			if len(item.Raw) < 256 {
				break
			}
			if data := inlineImage(value, name, kind, item.String()); data != nil {
				key := blobHash(data)
				e.blobs[key] = data
				*edits = append(*edits, edit{path: at, value: "blob:" + hex.EncodeToString(key[:])})
			}
		default:
			e.collect(item, at, edits)
		}
		return true
	})
}

// inlineImage decodes base64 image data held as a data URL, beside an image MIME type, or as a generated image.
func inlineImage(parent ojson.Result, name, kind, text string) []byte {
	encoded := ""
	switch {
	case strings.HasPrefix(text, "data:image/"):
		_, encoded, _ = strings.Cut(text, ";base64,")
	case name == "data":
		mime := parent.Get("media_type").String() + parent.Get("mimeType").String() + parent.Get("mime_type").String()
		if strings.HasPrefix(mime, "image/") {
			encoded = text
		}
	case name == "result" && kind == "image_generation_call":
		encoded = text
	}
	if encoded == "" {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	return data
}

func (e *promptEntry) parseReply(x *exchange) {
	events := x.events
	var body []byte
	if events == nil {
		body = middleware.DecodeCapturedBody(x.reply, x.replyEncoding, captureLimit)
		if len(body) == 0 {
			return
		}
		if x.status >= 400 || e.format == "raw" {
			e.reply = body
			return
		}
		events = replyEvents(body)
	} else if x.status >= 400 {
		if len(events) > 0 {
			e.reply = events[len(events)-1]
		}
		return
	}
	var reply []byte
	switch e.format {
	case "claude":
		reply = claudeReply(events)
	case "openai":
		reply = openaiReply(events)
	case "responses":
		reply, e.response = responsesReply(events)
	case "gemini":
		reply = geminiReply(events)
	}
	if reply == nil {
		// Kept whole rather than dropped when the reply is in a shape the log does not know.
		e.reply = body
		return
	}
	e.reply = e.canonical(string(reply))
}

// replyEvents splits a client response into its JSON documents: server-sent event data, a streamed JSON array,
// newline-delimited JSON or a single document.
func replyEvents(body []byte) [][]byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '[' {
		items := ojson.ParseBytes(trimmed).Array()
		out := make([][]byte, len(items))
		for i, item := range items {
			out[i] = []byte(item.Raw)
		}
		return out
	}
	if trimmed[0] == '{' && ojson.ValidBytes(trimmed) {
		return [][]byte{trimmed}
	}
	var events [][]byte
	for _, line := range bytes.Split(trimmed, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if data, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			line = bytes.TrimSpace(data)
		}
		if len(line) > 0 && line[0] == '{' {
			events = append(events, line)
		}
	}
	return events
}

func claudeReply(events [][]byte) []byte {
	type block struct {
		start                 string
		text, thinking, input strings.Builder
	}
	var blocks []*block
	index := map[int64]*block{}
	for _, event := range events {
		root := ojson.ParseBytes(event)
		switch root.Get("type").String() {
		case "message":
			reply := ojson.NewDocString(`{"role":"assistant","content":[]}`)
			if content := root.Get("content"); content.IsArray() {
				_ = reply.SetRaw("content", content.Raw)
			}
			return reply.Bytes()
		case "content_block_start":
			item := &block{start: root.Get("content_block").Raw}
			index[root.Get("index").Int()] = item
			blocks = append(blocks, item)
		case "content_block_delta":
			item := index[root.Get("index").Int()]
			if item == nil {
				continue
			}
			delta := root.Get("delta")
			switch delta.Get("type").String() {
			case "text_delta":
				item.text.WriteString(delta.Get("text").String())
			case "thinking_delta":
				item.thinking.WriteString(delta.Get("thinking").String())
			case "input_json_delta":
				item.input.WriteString(delta.Get("partial_json").String())
			}
		}
	}
	if len(blocks) == 0 {
		return nil
	}
	reply := ojson.NewDocString(`{"role":"assistant","content":[]}`)
	for _, item := range blocks {
		part := ojson.NewDocString(item.start)
		if item.text.Len() > 0 {
			_ = part.Set("text", item.text.String())
		}
		if item.thinking.Len() > 0 {
			_ = part.Set("thinking", item.thinking.String())
		}
		if input := item.input.String(); ojson.Valid(input) {
			_ = part.SetRaw("input", input)
		} else if input != "" {
			_ = part.Set("input", input)
		}
		_ = reply.SetRawBytes("content.-1", part.Bytes())
	}
	return reply.Bytes()
}

func openaiReply(events [][]byte) []byte {
	type call struct {
		id, name  string
		arguments strings.Builder
	}
	var content, reasoning strings.Builder
	var calls []*call
	index := map[int64]*call{}
	for _, event := range events {
		choice := ojson.ParseBytes(event).Get("choices.0")
		if message := choice.Get("message"); message.IsObject() {
			return []byte(message.Raw)
		}
		delta := choice.Get("delta")
		content.WriteString(delta.Get("content").String())
		reasoning.WriteString(delta.Get("reasoning_content").String())
		if value := delta.Get("reasoning"); value.Type == ojson.String {
			reasoning.WriteString(value.String())
		}
		for _, item := range delta.Get("tool_calls").Array() {
			position := item.Get("index").Int()
			target := index[position]
			if target == nil {
				target = &call{}
				index[position] = target
				calls = append(calls, target)
			}
			if id := item.Get("id").String(); id != "" {
				target.id = id
			}
			if name := item.Get("function.name").String(); name != "" {
				target.name = name
			}
			target.arguments.WriteString(item.Get("function.arguments").String())
		}
	}
	if content.Len() == 0 && reasoning.Len() == 0 && len(calls) == 0 {
		return nil
	}
	reply := ojson.NewDocString(`{"role":"assistant"}`)
	if reasoning.Len() > 0 {
		_ = reply.Set("reasoning_content", reasoning.String())
	}
	if content.Len() > 0 {
		_ = reply.Set("content", content.String())
	}
	if len(calls) > 0 {
		_ = reply.SetRaw("tool_calls", "[]")
	}
	for _, target := range calls {
		item := ojson.NewDocString(`{"type":"function","function":{}}`)
		_ = item.Set("id", target.id)
		_ = item.Set("function.name", target.name)
		_ = item.Set("function.arguments", target.arguments.String())
		_ = reply.SetRawBytes("tool_calls.-1", item.Bytes())
	}
	return reply.Bytes()
}

// responsesReply returns the output items and the response ID. The final response usually lists every item,
// otherwise the items finished during the stream are used.
func responsesReply(events [][]byte) ([]byte, string) {
	var items []string
	var output ojson.Result
	id := ""
	for _, event := range events {
		root := ojson.ParseBytes(event)
		switch root.Get("type").String() {
		case "response.output_item.done":
			items = append(items, root.Get("item").Raw)
		case "response.completed", "response.incomplete", "response.failed":
			response := root.Get("response")
			id, output = response.Get("id").String(), response.Get("output")
		default:
			if root.Get("output").IsArray() {
				id, output = root.Get("id").String(), root.Get("output")
			}
		}
	}
	if final := output.Array(); len(final) > 0 {
		items = items[:0]
		for _, item := range final {
			items = append(items, item.Raw)
		}
	}
	if len(items) == 0 {
		return nil, id
	}
	reply := ojson.NewDocString(`[]`)
	for _, item := range items {
		_ = reply.SetRaw("-1", item)
	}
	return reply.Bytes(), id
}

// geminiReply joins streamed text into whole parts, keeping thoughts apart from the answer.
func geminiReply(events [][]byte) []byte {
	reply := ojson.NewDocString(`{"role":"model","parts":[]}`)
	var text strings.Builder
	thought, empty := false, true
	flush := func() {
		if text.Len() == 0 {
			return
		}
		part := ojson.NewDocString(`{"text":""}`)
		_ = part.Set("text", text.String())
		if thought {
			_ = part.SetRaw("thought", "true")
		}
		_ = reply.SetRawBytes("parts.-1", part.Bytes())
		text.Reset()
		empty = false
	}
	for _, event := range events {
		for _, part := range ojson.ParseBytes(event).Get("candidates.0.content.parts").Array() {
			value := part.Get("text")
			if !value.Exists() {
				flush()
				_ = reply.SetRaw("parts.-1", part.Raw)
				empty = false
				continue
			}
			if isThought := part.Get("thought").Bool(); isThought != thought {
				flush()
				thought = isThought
			}
			text.WriteString(value.String())
		}
	}
	flush()
	if empty {
		return nil
	}
	return reply.Bytes()
}
