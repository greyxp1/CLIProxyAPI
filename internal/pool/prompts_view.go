package pool

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/MoeForge/moego/ojson"
)

// shownPart is one piece of a stored message, read alike for every format. Calls and their results share an ID.
type shownPart struct {
	// Kind is text, thinking, call, result or image. An image's text is its blob hash.
	Kind, Name, ID, Text string
}

type shownMessage struct {
	Role  string
	Parts []shownPart
}

func textPart(kind, text string) shownPart { return shownPart{Kind: kind, Text: text} }

func imagePart(value string) shownPart {
	if hash, ok := strings.CutPrefix(value, "blob:"); ok {
		return shownPart{Kind: "image", Text: hash}
	}
	if strings.HasPrefix(value, "http") {
		return textPart("text", value)
	}
	return textPart("text", "[image]")
}

// plainText reads tool output, which may be a string, a list of content blocks or any JSON value.
func plainText(value ojson.Result) string {
	switch {
	case value.Type == ojson.String:
		return value.String()
	case value.IsArray():
		var lines []string
		for _, item := range value.Array() {
			if item.Type == ojson.String {
				lines = append(lines, item.String())
			} else if text := item.Get("text"); text.Exists() {
				lines = append(lines, text.String())
			} else if _, image := imageBlock(item); !image {
				lines = append(lines, item.Raw)
			}
		}
		return strings.Join(lines, "\n")
	}
	return value.Raw
}

// imageBlock reads a Claude, Responses or Chat Completions image content block.
func imageBlock(block ojson.Result) (shownPart, bool) {
	switch block.Get("type").String() {
	case "image":
		return imagePart(block.Get("source.data").String() + block.Get("source.url").String()), true
	case "input_image":
		return imagePart(block.Get("image_url").String()), true
	case "image_url":
		return imagePart(block.Get("image_url.url").String()), true
	}
	return shownPart{}, false
}

// images lists the images inside tool output content blocks.
func images(value ojson.Result) []shownPart {
	var parts []shownPart
	for _, item := range value.Array() {
		if part, ok := imageBlock(item); ok {
			parts = append(parts, part)
		}
	}
	return parts
}

func showRole(role string) string {
	switch role {
	case "model":
		return "assistant"
	case "developer":
		return "system"
	case "":
		return "user"
	}
	return role
}

// showMessages turns a stored message, or a stored reply, into parts read alike for every format.
func showMessages(format string, raw []byte) []shownMessage {
	root := ojson.ParseBytes(raw)
	if format == "raw" || !ojson.ValidBytes(raw) {
		return []shownMessage{{Role: "user", Parts: []shownPart{textPart("text", string(raw))}}}
	}
	switch format {
	case "claude":
		return []shownMessage{{Role: showRole(root.Get("role").String()), Parts: claudeParts(root.Get("content"))}}
	case "openai":
		return []shownMessage{openaiMessage(root)}
	case "responses":
		if !root.IsArray() {
			return responsesItem(root)
		}
		var out []shownMessage
		for _, item := range root.Array() {
			out = append(out, responsesItem(item)...)
		}
		return out
	case "gemini":
		return []shownMessage{geminiMessage(root)}
	}
	return nil
}

func claudeParts(content ojson.Result) []shownPart {
	if content.Type == ojson.String {
		return []shownPart{textPart("text", content.String())}
	}
	var parts []shownPart
	for _, block := range content.Array() {
		if part, ok := imageBlock(block); ok {
			parts = append(parts, part)
			continue
		}
		kind := block.Get("type").String()
		switch {
		case kind == "text":
			parts = append(parts, textPart("text", block.Get("text").String()))
		case kind == "thinking":
			parts = append(parts, textPart("thinking", block.Get("thinking").String()))
		case kind == "redacted_thinking":
		case kind == "tool_use" || kind == "server_tool_use" || kind == "mcp_tool_use":
			parts = append(parts, shownPart{Kind: "call", Name: block.Get("name").String(), ID: block.Get("id").String(), Text: block.Get("input").Raw})
		case strings.HasSuffix(kind, "tool_result"):
			result := block.Get("content")
			parts = append(parts, shownPart{Kind: "result", ID: block.Get("tool_use_id").String(), Text: plainText(result)})
			parts = append(parts, images(result)...)
		case kind == "document":
			parts = append(parts, textPart("text", "[document] "+block.Get("title").String()))
		default:
			parts = append(parts, shownPart{Kind: "call", Name: kind, Text: block.Raw})
		}
	}
	return parts
}

func openaiMessage(root ojson.Result) shownMessage {
	message := shownMessage{Role: showRole(root.Get("role").String())}
	if reasoning := root.Get("reasoning_content").String(); reasoning != "" {
		message.Parts = append(message.Parts, textPart("thinking", reasoning))
	}
	content := root.Get("content")
	if message.Role == "tool" {
		message.Parts = append(message.Parts, shownPart{Kind: "result", ID: root.Get("tool_call_id").String(), Text: plainText(content)})
		message.Parts = append(message.Parts, images(content)...)
	} else if content.Type == ojson.String {
		message.Parts = append(message.Parts, textPart("text", content.String()))
	} else {
		message.Parts = append(message.Parts, contentParts(content, "text")...)
	}
	for _, call := range root.Get("tool_calls").Array() {
		message.Parts = append(message.Parts, shownPart{Kind: "call", Name: call.Get("function.name").String(), ID: call.Get("id").String(), Text: call.Get("function.arguments").String()})
	}
	return message
}

// contentParts shows an OpenAI content array, with its text as kind.
func contentParts(content ojson.Result, kind string) []shownPart {
	var parts []shownPart
	for _, part := range content.Array() {
		if image, ok := imageBlock(part); ok {
			parts = append(parts, image)
			continue
		}
		switch part.Get("type").String() {
		case "input_text", "output_text", "text":
			parts = append(parts, textPart(kind, part.Get("text").String()))
		case "refusal":
			parts = append(parts, textPart("text", part.Get("refusal").String()))
		default:
			parts = append(parts, textPart("text", "["+part.Get("type").String()+"]"))
		}
	}
	return parts
}

func responsesItem(item ojson.Result) []shownMessage {
	assistant := func(parts ...shownPart) []shownMessage {
		return []shownMessage{{Role: "assistant", Parts: parts}}
	}
	id := item.Get("call_id").String()
	switch kind := item.Get("type").String(); kind {
	case "", "message":
		message := shownMessage{Role: showRole(item.Get("role").String())}
		kind := "text"
		if message.Role == "assistant" && item.Get("phase").String() == "commentary" {
			kind = "commentary"
		}
		content := item.Get("content")
		if content.Type == ojson.String {
			message.Parts = append(message.Parts, textPart(kind, content.String()))
		}
		message.Parts = append(message.Parts, contentParts(content, kind)...)
		return []shownMessage{message}
	case "reasoning":
		var lines []string
		for _, part := range item.Get("summary").Array() {
			lines = append(lines, part.Get("text").String())
		}
		if len(lines) == 0 {
			for _, part := range item.Get("content").Array() {
				lines = append(lines, part.Get("text").String())
			}
		}
		if len(lines) == 0 {
			return nil
		}
		return assistant(textPart("thinking", strings.Join(lines, "\n\n")))
	case "function_call":
		return assistant(shownPart{Kind: "call", Name: item.Get("name").String(), ID: id, Text: item.Get("arguments").String()})
	case "custom_tool_call":
		return assistant(shownPart{Kind: "call", Name: item.Get("name").String(), ID: id, Text: item.Get("input").String()})
	case "local_shell_call":
		return assistant(shownPart{Kind: "call", Name: "local_shell", ID: id, Text: item.Get("action").Raw})
	case "web_search_call":
		return assistant(shownPart{Kind: "call", Name: "web_search", Text: item.Get("action").Raw})
	case "function_call_output", "custom_tool_call_output", "local_shell_call_output":
		output := item.Get("output")
		return []shownMessage{{Role: "tool", Parts: append([]shownPart{{Kind: "result", ID: id, Text: plainText(output)}}, images(output)...)}}
	case "image_generation_call":
		return assistant(imagePart(item.Get("result").String()))
	case "additional_tools":
		return nil
	case "compaction", "compaction_summary":
		return assistant(shownPart{Kind: "call", Name: "compaction"})
	default:
		return assistant(shownPart{Kind: "call", Name: kind, ID: id, Text: item.Raw})
	}
}

func geminiMessage(root ojson.Result) shownMessage {
	message := shownMessage{Role: showRole(root.Get("role").String())}
	for _, part := range root.Get("parts").Array() {
		switch {
		case part.Get("text").Exists():
			kind := "text"
			if part.Get("thought").Bool() {
				kind = "thinking"
			}
			message.Parts = append(message.Parts, textPart(kind, part.Get("text").String()))
		case part.Get("functionCall").Exists():
			call := part.Get("functionCall")
			message.Parts = append(message.Parts, shownPart{Kind: "call", Name: call.Get("name").String(), ID: geminiCallID(call), Text: call.Get("args").Raw})
		case part.Get("functionResponse").Exists():
			response := part.Get("functionResponse")
			message.Role = "tool"
			output := response.Get("response")
			if text := output.Get("output"); text.Type == ojson.String {
				output = text
			}
			message.Parts = append(message.Parts, shownPart{Kind: "result", ID: geminiCallID(response), Text: plainText(output)})
		case part.Get("inlineData").Exists() || part.Get("inline_data").Exists():
			message.Parts = append(message.Parts, imagePart(part.Get("inlineData.data").String()+part.Get("inline_data.data").String()))
		default:
			message.Parts = append(message.Parts, shownPart{Kind: "call", Name: "part", Text: part.Raw})
		}
	}
	return message
}

// geminiCallID pairs Gemini calls with responses by ID, or by tool name when the client sends none.
func geminiCallID(value ojson.Result) string {
	if id := value.Get("id").String(); id != "" {
		return id
	}
	return "name:" + value.Get("name").String()
}

// systemParts reads a system string, a text block or Gemini's system instruction.
func systemParts(raw []byte) []shownPart {
	root := ojson.ParseBytes(raw)
	switch {
	case root.Type == ojson.String:
		return []shownPart{textPart("text", root.String())}
	case root.Get("text").Exists():
		return []shownPart{textPart("text", root.Get("text").String())}
	case root.Get("parts").IsArray():
		return geminiMessage(root).Parts
	}
	return []shownPart{textPart("text", string(raw))}
}

func toolNames(raw []byte) []string {
	root := ojson.ParseBytes(raw)
	for _, path := range []string{"name", "function.name"} {
		if name := root.Get(path).String(); name != "" {
			return []string{name}
		}
	}
	var names []string
	for _, declaration := range root.Get("functionDeclarations").Array() {
		names = append(names, declaration.Get("name").String())
	}
	if len(names) > 0 {
		return names
	}
	if kind := root.Get("type").String(); kind != "" {
		return []string{kind}
	}
	for key := range root.Keys() {
		return []string{key.String()}
	}
	return nil
}

func clip(text string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	return string(runes[:min(len(runes), limit)])
}

// Harness context that clients wrap in tags around what the user typed.
var noiseTags = map[string]bool{
	"system-reminder": true, "environment_context": true, "t3_context": true, "permissions instructions": true,
	"user_instructions": true, "INSTRUCTIONS": true, "skills_instructions": true, "apps_instructions": true,
	"collaboration_mode": true, "local-command-stdout": true, "local-command-stderr": true, "local-command-caveat": true,
	"command-message": true, "turn_aborted": true,
}

// stripTags removes harness blocks such as <system-reminder>…</system-reminder>, matching a tag by its name with
// or without attributes. Unclosed tags are kept.
func stripTags(text string) string {
	var out strings.Builder
	for {
		start := strings.IndexByte(text, '<')
		if start < 0 {
			break
		}
		end := strings.IndexByte(text[start:], '>')
		if end > 1 && end < 256 && !strings.ContainsAny(text[start+1:start+end], "\n</") {
			name := text[start+1 : start+end]
			if !noiseTags[name] {
				name, _, _ = strings.Cut(name, " ")
			}
			if noiseTags[name] || strings.HasPrefix(name, "t3_code_") {
				closing := "</" + name + ">"
				if stop := strings.Index(text[start+end:], closing); stop >= 0 {
					out.WriteString(text[:start])
					text = text[start+end+stop+len(closing):]
					continue
				}
			}
		}
		out.WriteString(text[:start+1])
		text = text[start+1:]
	}
	out.WriteString(text)
	return out.String()
}

type imageLabels struct{ saved, source, ref int }

// attachments takes T3 Code's attachment markers, [Kind: label; ref=…] and [Attached image "name" is saved at: …],
// out of the text and returns them as short chip labels.
func attachments(text string, inline *imageLabels) (string, []string) {
	var chips []string
	var out strings.Builder
	for {
		start := strings.IndexByte(text, '[')
		if start < 0 {
			break
		}
		end := strings.IndexAny(text[start:], "]\n")
		if end < 0 || text[start+end] != ']' {
			out.WriteString(text[:start+1])
			text = text[start+1:]
			continue
		}
		marker, chip := text[start+1:start+end], ""
		var remaining *int
		if rest, ok := strings.CutPrefix(marker, "Attached "); ok && strings.Contains(rest, " is saved at: ") {
			if _, name, found := strings.Cut(rest, "\""); found {
				chip, _, _ = strings.Cut(name, "\"")
				if strings.HasPrefix(rest, "image ") {
					remaining = &inline.saved
				}
			}
		} else if path, ok := strings.CutPrefix(marker, "Image: source: "); ok {
			// Claude Code names a pasted image by where it saved it.
			remaining = &inline.source
			chip = path[strings.LastIndexAny(path, "/\\")+1:]
		} else if kind, label, ok := strings.Cut(marker, ": "); ok && strings.Contains(label, "; ref=") && !strings.ContainsAny(kind, " \t") {
			label, _, _ = strings.Cut(label, "; ref=")
			chip = kind + ": " + label
			if kind == "Image" {
				remaining = &inline.ref
				chip = label
			}
		}
		if chip == "" {
			out.WriteString(text[:start+1])
			text = text[start+1:]
			continue
		}
		out.WriteString(text[:start])
		if remaining != nil && *remaining > 0 {
			if remaining == &inline.ref {
				out.WriteString("[" + chip + "](t3-context://image)")
			}
			*remaining--
		} else {
			chips = append(chips, chip)
		}
		text = text[start+end+1:]
	}
	out.WriteString(text)
	cleaned := out.String()
	for strings.Contains(cleaned, "\n\n\n") {
		cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(cleaned), chips
}

// cleanUser keeps what the user typed. It returns the text, the sender when another agent wrote it, and a work
// label for text the harness inserted in the user's place, such as a compacted history.
func cleanUser(text string) (string, string, string) {
	if header, body, ok := strings.Cut(text, "\n"); ok && strings.HasPrefix(header, "[Historical user; user_message; thread=") && strings.HasSuffix(header, "]") {
		text = body
	}
	text = stripTags(citations(text))
	for _, tag := range []string{"USER_REQUEST", "user_request"} {
		if _, inner, found := strings.Cut(text, "<"+tag+">"); found {
			if request, _, closed := strings.Cut(inner, "</"+tag+">"); closed {
				text = request
			}
		}
	}
	text = strings.TrimSpace(text)
	for _, prefix := range []string{"# AGENTS.md instructions", "Caveat: The messages below were generated by the user while running local commands", "The following is a <SYSTEM_MESSAGE>"} {
		if strings.HasPrefix(text, prefix) {
			return "", "", ""
		}
	}
	if strings.HasPrefix(text, "This session is being continued from a previous conversation") {
		return text, "", "Compacted context"
	}
	if strings.HasPrefix(text, "Context handoff (") {
		return text, "", "Context handoff"
	}
	from := ""
	header, rest, _ := strings.Cut(text, "\n")
	header = strings.TrimSpace(header)
	switch {
	case strings.HasPrefix(header, "[T3 Code: ") && strings.HasSuffix(header, "]"):
		switch {
		case strings.Contains(header, "the agent in T3 thread "):
			_, thread, _ := strings.Cut(header, "the agent in T3 thread \"")
			thread, _, _ = strings.Cut(thread, "\"")
			thread = thread[strings.LastIndex(thread, ":")+1:]
			from = "Agent " + thread[:min(len(thread), 8)]
		case strings.Contains(header, "scheduled task"):
			from = "Scheduled task"
		default:
			from = "T3 Code tools"
		}
		text = strings.TrimSpace(rest)
	case strings.HasPrefix(header, "Delegated task ") && strings.Contains(header, " ["):
		// T3 Code reports a child thread's result as Delegated task <id> (<title>) in child thread <id> [<status>]:
		status := header[strings.LastIndex(header, "[")+1:]
		status, _, _ = strings.Cut(status, "]")
		title := ""
		if open, end := strings.Index(header, " ("), strings.LastIndex(header, ") "); open >= 0 && end > open {
			title = ": " + header[open+2:end]
		}
		from = "Task " + status + title
		text = strings.TrimSpace(rest)
	}
	return text, from, ""
}

// citations turns T3 Code's quoted-reply block into the quotes and the user's comments on them.
func citations(text string) string {
	start, end := strings.Index(text, "<assistant_citations>"), strings.Index(text, "</assistant_citations>")
	if start < 0 || end < start {
		return text
	}
	block := text[start+len("<assistant_citations>") : end]
	var quotes []string
	if open, last := strings.Index(block, "["), strings.LastIndex(block, "]"); open >= 0 && last > open {
		for _, item := range ojson.Parse(block[open : last+1]).Array() {
			citation := item.Get("citation")
			quote := "> " + clip(citation.Get("text").String(), 160)
			if comment := strings.TrimSpace(item.Get("comment").String() + citation.Get("comment").String()); comment != "" {
				quote += "\n" + comment
			}
			quotes = append(quotes, quote)
		}
	}
	return strings.TrimSpace(text[:start] + "\n\n" + strings.Join(quotes, "\n\n") + text[end+len("</assistant_citations>"):])
}

// field reads the first string argument named like one of names, ignoring case.
func field(args ojson.Result, names ...string) string {
	found := ""
	args.ForEach(func(key, value ojson.Result) bool {
		for _, name := range names {
			if strings.EqualFold(key.String(), name) && value.Type == ojson.String {
				found = value.String()
				return false
			}
		}
		return true
	})
	return found
}

// command reads a shell call's command line, unwrapping the bash -lc form Codex sends.
func command(args ojson.Result) string {
	for _, name := range []string{"command", "cmd", "CommandLine"} {
		value := args.Get(name)
		if value.Type == ojson.String {
			return value.String()
		}
		if parts := value.Array(); value.IsArray() && len(parts) > 0 {
			if len(parts) == 3 && strings.HasPrefix(parts[1].String(), "-") && strings.HasSuffix(parts[0].String(), "sh") {
				return parts[2].String()
			}
			words := make([]string, len(parts))
			for i, part := range parts {
				words[i] = part.String()
			}
			return strings.Join(words, " ")
		}
	}
	return ""
}

// patchPaths lists the files an apply_patch body touches.
func patchPaths(patch string) []string {
	var paths []string
	for _, line := range strings.Split(patch, "\n") {
		for _, prefix := range []string{"*** Update File: ", "*** Add File: ", "*** Delete File: "} {
			if path, ok := strings.CutPrefix(line, prefix); ok {
				paths = append(paths, strings.TrimSpace(path))
			}
		}
	}
	return paths
}

var (
	shellTools  = map[string]bool{"bash": true, "exec": true, "exec_command": true, "shell": true, "local_shell": true, "shell_command": true, "run_shell_command": true, "execute_command": true, "run_terminal_cmd": true, "run_command": true}
	readTools   = map[string]bool{"read": true, "read_file": true, "view": true, "view_file": true, "read_many_files": true}
	editTools   = map[string]bool{"edit": true, "write": true, "multiedit": true, "apply_patch": true, "str_replace_editor": true, "write_file": true, "edit_file": true, "replace": true, "notebookedit": true, "create_file": true, "write_to_file": true, "replace_file_content": true, "multi_replace_file_content": true}
	searchTools = map[string]bool{"grep": true, "glob": true, "search": true, "web_search": true, "websearch": true, "google_web_search": true, "search_web": true, "search_files": true, "search_file_content": true, "codebase_search": true, "grep_search": true, "find_by_name": true, "file_search": true}
)

// workLabel names a tool call the way T3 Code does: Ran, Read, Edited or Searched with its target, MCP tools by
// their short name and anything else by its name. It also returns the input worth showing when expanded.
func workLabel(name, input string) (verb, target string, mono bool, detail string) {
	short := name
	if strings.HasPrefix(name, "mcp__") {
		short = name[strings.LastIndex(name, "__")+2:]
	} else if rest, ok := strings.CutPrefix(name, "mcp_"); ok {
		// Gemini clients name MCP tools mcp_<server>_<tool>.
		if _, tool, found := strings.Cut(rest, "_"); found {
			short = tool
		}
	}
	args := ojson.Parse(input)
	if !args.IsObject() {
		args = ojson.Result{}
	}
	lower := strings.ToLower(short)
	switch {
	case shellTools[lower]:
		line := command(args)
		if line == "" && !strings.HasPrefix(strings.TrimSpace(input), "{") {
			line = strings.TrimSpace(input)
		}
		if line != "" {
			return "Ran", line, true, line
		}
	case readTools[lower]:
		if path := field(args, "file_path", "path", "absolute_path", "AbsolutePath", "target_file", "filePath", "notebook_path"); path != "" {
			return "Read", path, true, input
		}
	case editTools[lower]:
		path := field(args, "file_path", "path", "target_file", "TargetFile", "filePath", "notebook_path")
		patch := input
		if body := field(args, "input", "patch"); body != "" {
			patch = body
		}
		if paths := patchPaths(patch); path == "" && len(paths) > 0 {
			path = paths[0]
			if len(paths) > 1 {
				path += " and " + strconv.Itoa(len(paths)-1) + " more"
			}
			input = patch
		}
		if path != "" {
			return "Edited", path, true, input
		}
	case searchTools[lower]:
		if query := field(args, "query", "pattern", "q", "regex", "search_query", "Query", "Pattern"); query != "" {
			return "Searched", query, false, input
		}
	case lower == "compaction":
		return "Compacted context", "", false, ""
	}
	if subject := field(args, "description", "title"); subject != "" {
		return short, subject, false, input
	}
	return short, "", false, input
}

// transcriptItem is one row of a conversation as the page shows it.
type transcriptItem struct {
	// Kind is setup, user, assistant, commentary, thought, work, result or error.
	Kind   string   `json:"kind"`
	Text   string   `json:"text,omitempty"`
	Model  string   `json:"model,omitempty"`
	From   string   `json:"from,omitempty"`
	Images []string `json:"images,omitempty"`
	Chips  []string `json:"chips,omitempty"`
	At     int64    `json:"at,omitempty"`
	ID     string   `json:"id,omitempty"`
	Verb   string   `json:"verb,omitempty"`
	Target string   `json:"target,omitempty"`
	Mono   bool     `json:"mono,omitempty"`
	System []string `json:"system,omitempty"`
	Tools  []string `json:"tools,omitempty"`
}

type threadMetadata struct {
	project, thread string
	references      map[string]string
}

func projectName(cwd string) string {
	if _, worktree, ok := strings.Cut(cwd, "/.t3/worktrees/"); ok {
		project, _, _ := strings.Cut(worktree, "/")
		return project
	}
	if strings.Contains(cwd, "/.t3/scratch/") {
		return ""
	}
	return cwd[strings.LastIndexByte(cwd, '/')+1:]
}

// Read T3's metadata before cleanUser removes the surrounding context.
func (m *threadMetadata) observe(text string) {
	if strings.HasPrefix(text, "<environment_context>") && m.project == "" {
		if _, rest, ok := strings.Cut(text, "<cwd>"); ok {
			if cwd, _, closed := strings.Cut(rest, "</cwd>"); closed {
				m.project = projectName(cwd)
			}
		}
	}
	if strings.HasPrefix(text, "Context handoff (") {
		if _, rest, ok := strings.Cut(text, "Thread: "); ok {
			if id, _, found := strings.Cut(rest, ". Covered app runs:"); found {
				m.thread = id
			}
		}
	}
	for {
		_, rest, found := strings.Cut(text, `<context kind="thread" `)
		if !found {
			return
		}
		block, after, closed := strings.Cut(rest, "</context>")
		if !closed {
			return
		}
		text = after
		_, fields, ok := strings.Cut(block, "\ntitle: ")
		title, fields, hasID := strings.Cut(fields, "\nthreadId: ")
		id, _, _ := strings.Cut(fields, "\n")
		if ok && hasID && id != "" && title != "" {
			if m.references == nil {
				m.references = make(map[string]string)
			}
			m.references[id] = clip(title, 100)
		}
	}
}

type transcript struct {
	threadMetadata
	prediction bool
	items      []transcriptItem
	format     string
	// setup collects the system prompt and tools of the first turn shown, while collecting.
	setup      *transcriptItem
	collecting bool
}

func (t *transcript) last() *transcriptItem {
	if len(t.items) == 0 {
		return nil
	}
	return &t.items[len(t.items)-1]
}

func (t *transcript) add(messages []shownMessage, model string, at int64) {
	for _, message := range messages {
		switch message.Role {
		case "system":
			for _, part := range message.Parts {
				if t.collecting && part.Kind == "text" {
					t.setup.System = append(t.setup.System, part.Text)
				}
			}
		case "assistant":
			t.assistant(message.Parts, model, at)
		default:
			t.user(message.Parts, at)
		}
	}
}

func (t *transcript) user(parts []shownPart, at int64) {
	var bubble *transcriptItem
	flush := func() {
		if bubble != nil && (bubble.Text != "" || len(bubble.Images) > 0 || len(bubble.Chips) > 0) {
			t.items = append(t.items, *bubble)
		}
		bubble = nil
	}
	// Clients add notes such as "Tool loaded." beside tool results. They belong to the result, not the user.
	// The same image can have a T3 reference, a saved path and a Claude source path.
	var images int
	result := -1
	var notes []string
	for _, part := range parts {
		if part.Kind == "result" {
			result = 0
		} else if part.Kind == "image" {
			images++
		}
	}
	inline := imageLabels{images, images, images}
	for _, part := range parts {
		switch part.Kind {
		case "text":
			t.observe(part.Text)
			text, from, note := cleanUser(part.Text)
			text, chips := attachments(text, &inline)
			if note != "" {
				flush()
				t.items = append(t.items, transcriptItem{Kind: "work", Verb: note, Text: text})
				continue
			}
			if text == "" && len(chips) == 0 {
				continue
			}
			if result >= 0 {
				if text != "" {
					notes = append(notes, text)
				}
				continue
			}
			if bubble == nil {
				bubble = &transcriptItem{Kind: "user", At: at}
			}
			if from != "" {
				bubble.From = from
			}
			bubble.Chips = append(bubble.Chips, chips...)
			if bubble.Text != "" && text != "" {
				bubble.Text += "\n\n"
			}
			bubble.Text += text
		case "image":
			if last := t.last(); bubble == nil && last != nil && last.Kind == "result" {
				last.Images = append(last.Images, part.Text)
				continue
			}
			if bubble == nil {
				bubble = &transcriptItem{Kind: "user", At: at}
			}
			bubble.Images = append(bubble.Images, part.Text)
		case "result":
			flush()
			result = len(t.items)
			t.items = append(t.items, transcriptItem{Kind: "result", ID: part.ID, Text: part.Text})
		default:
			flush()
			t.assistant([]shownPart{part}, "", at)
		}
	}
	flush()
	if result >= 0 && len(notes) > 0 {
		t.items[result].Text = strings.TrimSpace(t.items[result].Text + "\n\n" + strings.Join(notes, "\n\n"))
	}
}

func (t *transcript) assistant(parts []shownPart, model string, at int64) {
	for _, part := range parts {
		switch part.Kind {
		case "commentary":
			t.items = append(t.items, transcriptItem{Kind: "commentary", Text: part.Text, Model: model, At: at})
		case "text":
			if strings.TrimSpace(part.Text) == "" {
				continue
			}
			if last := t.last(); last != nil && last.Kind == "assistant" && len(last.Images) == 0 {
				last.Text += "\n\n" + part.Text
				continue
			}
			t.items = append(t.items, transcriptItem{Kind: "assistant", Text: part.Text, Model: model, At: at})
		case "thinking":
			if strings.TrimSpace(part.Text) != "" {
				t.items = append(t.items, transcriptItem{Kind: "thought", Text: part.Text, Model: model, At: at})
			}
		case "call":
			verb, target, mono, detail := workLabel(part.Name, part.Text)
			t.items = append(t.items, transcriptItem{Kind: "work", ID: part.ID, Verb: verb, Target: clip(target, 300), Mono: mono, Text: detail, Model: model, At: at})
		case "result":
			t.items = append(t.items, transcriptItem{Kind: "result", ID: part.ID, Text: part.Text})
		case "image":
			t.items = append(t.items, transcriptItem{Kind: "assistant", Images: []string{part.Text}, Model: model})
		}
	}
}

// chains finds the side requests to leave out: a lone request on another model than the conversation's, such as
// a title or quota check, when the conversation has a longer exchange.
func (p *Pool) chains(conversation int64) (map[int64]bool, error) {
	var model string
	if err := p.prompts.db.QueryRow(`SELECT model FROM conversations WHERE id = ?`, conversation).Scan(&model); err != nil {
		return nil, err
	}
	sizes := map[int64]int{}
	models := map[int64]string{}
	err := eachRow(context.Background(), p.prompts.db, `SELECT COALESCE(root, id), COUNT(*), MAX(model) FROM turns WHERE conversation = ? GROUP BY 1`, func(rows *sql.Rows) error {
		var root int64
		var count int
		var chainModel string
		errScan := rows.Scan(&root, &count, &chainModel)
		sizes[root], models[root] = count, chainModel
		return errScan
	}, conversation)
	if err != nil {
		return nil, err
	}
	hidden := map[int64]bool{}
	if len(sizes) > 1 {
		for root, count := range sizes {
			hidden[root] = count == 1 && models[root] != model
		}
	}
	return hidden, nil
}

type storedTurn struct {
	id, at, root                   int64
	model, format                  string
	status                         int
	system, tools, messages, reply []byte
	based, baseReplied             bool
}

// walk reads up to limit turns after a turn ID into one transcript, each message once and in order: a turn adds
// the messages its request added, minus the repeat of the reply before, and a request that starts over skips
// what was already shown.
func (p *Pool) walk(conversation, after int64, limit int) (transcript, string, error) {
	var out transcript
	hidden, err := p.chains(conversation)
	if err != nil {
		return out, "", err
	}
	seen := map[hash]bool{}
	size := len(hash{})
	mark := func(list []byte) {
		for ; len(list) >= size; list = list[size:] {
			seen[hash(list[:size])] = true
		}
	}
	// Reconnecting Responses clients can replay a suffix of a previous chain.
	// Keep only hashes until a replay actually needs older pages' output IDs.
	var previousReplies []hash
	outputs := make(map[string]bool)
	rememberOutputs := func(reply []byte) {
		for _, item := range ojson.ParseBytes(reply).Array() {
			if id := item.Get("id").String(); id != "" {
				outputs[id] = true
			}
		}
	}
	shown := contentKeys{}
	if after > 0 {
		err = eachRow(context.Background(), p.prompts.db, `SELECT messages, CASE WHEN format = 'responses' THEN reply END FROM turns WHERE conversation = ? AND id <= ?`, func(rows *sql.Rows) error {
			var list, reply []byte
			if errScan := rows.Scan(&list, &reply); errScan != nil {
				return errScan
			}
			if len(reply) == size {
				previousReplies = append(previousReplies, hash(reply))
			}
			mark(list)
			return nil
		}, conversation, after)
		if err != nil {
			return out, "", err
		}
		// The turn before the page is enough to spot a restarted request repeating it.
		var format string
		var list, reply []byte
		err = p.prompts.db.QueryRow(`SELECT format, messages, reply FROM turns WHERE conversation = ? AND id <= ? ORDER BY id DESC LIMIT 1`, conversation, after).Scan(&format, &list, &reply)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return out, "", err
		}
		if reply != nil {
			list = append(list, reply...)
		}
		for ; len(list) >= size; list = list[size:] {
			data, errBlob := p.prompts.blob(list[:size])
			if errBlob != nil {
				return out, "", errBlob
			}
			for _, message := range showMessages(format, data) {
				shown.remember(message)
			}
		}
	}
	var turns []storedTurn
	err = eachRow(context.Background(), p.prompts.db, `SELECT t.id, t.at, COALESCE(t.root, t.id), t.model, t.format, t.status, t.system, t.tools, t.messages, t.reply, t.base IS NOT NULL, IFNULL(b.reply IS NOT NULL, 0)
		FROM turns t LEFT JOIN turns b ON b.id = t.base WHERE t.conversation = ? AND t.id > ? ORDER BY t.id LIMIT ?`, func(rows *sql.Rows) error {
		var turn storedTurn
		errScan := rows.Scan(&turn.id, &turn.at, &turn.root, &turn.model, &turn.format, &turn.status, &turn.system, &turn.tools, &turn.messages, &turn.reply, &turn.based, &turn.baseReplied)
		turns = append(turns, turn)
		return errScan
	}, conversation, after, limit+1)
	if err != nil {
		return out, "", err
	}
	next := ""
	if len(turns) > limit {
		turns = turns[:limit]
		next = strconv.FormatInt(turns[limit-1].id, 10)
	}
	if after == 0 {
		out.setup, out.collecting = &transcriptItem{Kind: "setup"}, true
	}
	for _, turn := range turns {
		if hidden[turn.root] {
			mark(turn.messages)
			continue
		}
		// Codex forks the entire history for each next-message prediction.
		// Inspect the last message first so we never replay that copy as a thread.
		var tail []byte
		if turn.format == "responses" && len(turn.messages) >= size {
			tail, err = p.prompts.blob(turn.messages[len(turn.messages)-size:])
			if err != nil {
				return out, "", err
			}
			const prediction = "Predict the next message the user will send in this conversation. Reply with only that message,"
			if bytes.Contains(tail, []byte(prediction)) {
				last := ojson.ParseBytes(tail)
				if last.Get("role").String() == "user" && strings.HasPrefix(last.Get("content.0.text").String(), prediction) {
					out.prediction = true
					continue
				}
			}
		}
		if out.format == "" {
			out.format = turn.format
			if out.setup != nil {
				if err = p.setup(out.setup, turn); err != nil {
					return out, "", err
				}
			}
		}
		suggestion := false
		echo := turn.baseReplied
		for list := turn.messages; len(list) >= size; list = list[size:] {
			key := hash(list[:size])
			lastClaude := turn.format == "claude" && len(list) == size
			repeated := !turn.based && seen[key]
			if repeated && !lastClaude {
				continue
			}
			data := tail
			if data == nil || len(list) != size {
				data, err = p.prompts.blob(key[:])
				if err != nil {
					return out, "", err
				}
			}
			if turn.format == "responses" && len(turn.messages) > size {
				item := ojson.ParseBytes(data)
				id := item.Get("id").String()
				if id != "" && seen[key] {
					continue
				}
				if id != "" && (item.Get("role").String() == "assistant" || item.Get("type").String() == "reasoning" || strings.HasSuffix(item.Get("type").String(), "_call")) {
					for _, key := range previousReplies {
						reply, errBlob := p.prompts.blob(key[:])
						if errBlob != nil {
							return out, "", errBlob
						}
						rememberOutputs(reply)
					}
					previousReplies = nil
					if outputs[id] {
						continue
					}
				}
			}
			// The prediction request can also contain real history we have not seen yet.
			messages := showMessages(turn.format, data)
			if lastClaude && len(messages) == 1 && messages[0].Role == "user" {
				for _, part := range messages[0].Parts {
					if part.Kind == "text" && strings.HasPrefix(part.Text, "[SUGGESTION MODE: Suggest what the user might naturally type next into Claude Code.") {
						suggestion = true
						break
					}
				}
			}
			if suggestion {
				break
			}
			if repeated {
				continue
			}
			seen[key] = true
			var fresh []shownMessage
			for _, message := range messages {
				if echo && message.Role == "assistant" {
					continue
				}
				echo = false
				// A request that starts over repeats earlier messages, sometimes in another form.
				if !turn.based && !shown.fresh(message) {
					continue
				}
				shown.remember(message)
				fresh = append(fresh, message)
			}
			out.add(fresh, turn.model, turn.at)
		}
		// Only the first turn's system messages describe the setup.
		out.collecting = false
		if suggestion || turn.reply == nil {
			continue
		}
		reply, errBlob := p.prompts.blob(turn.reply)
		if errBlob != nil {
			return out, "", errBlob
		}
		if turn.status >= 400 {
			out.items = append(out.items, transcriptItem{Kind: "error", Text: clip(string(reply), 2000)})
			continue
		}
		if turn.format == "responses" {
			rememberOutputs(reply)
		}
		messages := showMessages(turn.format, reply)
		for _, message := range messages {
			shown.remember(message)
		}
		out.add(messages, turn.model, turn.at)
	}
	if setup := out.setup; setup != nil && (len(setup.System) > 0 || len(setup.Tools) > 0) {
		out.items = append([]transcriptItem{*setup}, out.items...)
	}
	return out, next, nil
}

// setup fills the setup row with a turn's system prompt and tool names.
func (p *Pool) setup(item *transcriptItem, turn storedTurn) error {
	system, err := p.listed(turn.system)
	if err != nil {
		return err
	}
	tools, err := p.listed(turn.tools)
	if err != nil {
		return err
	}
	for _, data := range system {
		for _, part := range systemParts(data) {
			// Claude Code's billing header changes every request and is no part of the prompt.
			if !strings.HasPrefix(part.Text, "x-anthropic-billing-header:") {
				item.System = append(item.System, part.Text)
			}
		}
	}
	for _, data := range tools {
		item.Tools = append(item.Tools, toolNames(data)...)
	}
	return nil
}

// listed loads the system blocks or tools a list blob names.
func (p *Pool) listed(list []byte) ([][]byte, error) {
	if list == nil {
		return nil, nil
	}
	hashes, err := p.prompts.blob(list)
	if err != nil {
		return nil, err
	}
	size := len(hash{})
	var parts [][]byte
	for ; len(hashes) >= size; hashes = hashes[size:] {
		data, errBlob := p.prompts.blob(hashes[:size])
		if errBlob != nil {
			return nil, errBlob
		}
		parts = append(parts, data)
	}
	return parts, nil
}

var appNames = map[string]string{"claude": "Claude Code", "responses": "Codex", "gemini": "Antigravity", "openai": "Chat"}

type promptSummary struct {
	first     int64
	brief     hash
	calls     map[hash]string
	auxiliary bool
	titleKey  hash
	threadMetadata
	failed  bool
	search  bool
	turns   int64
	title   string
	app     string
	prompts int
}

// summary reads a conversation's title, app and prompt count from its transcript, cached until it gains turns.
func (p *Pool) summary(conversation, turns int64) (promptSummary, error) {
	p.prompts.summaryMu.Lock()
	cached, ok := p.prompts.summaries[conversation]
	p.prompts.summaryMu.Unlock()
	if ok && cached.turns == turns {
		return cached, nil
	}
	out, _, err := p.walk(conversation, 0, math.MaxInt32)
	if err != nil {
		return promptSummary{}, err
	}
	result := promptSummary{turns: turns, app: appNames[out.format], auxiliary: true, threadMetadata: out.threadMetadata}
	if result.app == "" {
		result.app = "API"
	}

	for _, item := range out.items {
		switch item.Kind {
		case "error":
			result.failed = true
		case "setup":
			for _, line := range item.System {
				if _, rest, ok := strings.Cut(line, "Primary working directory: "); ok && result.project == "" {
					cwd, _, _ := strings.Cut(rest, "\n")
					result.project = projectName(cwd)
				}
			}
			result.search = len(item.System) == 1 && strings.HasPrefix(item.System[0], "You are a search engine bot.")
		case "user":
			result.prompts++
			text := item.Text
			if strings.HasPrefix(text, "<tools-used-before-summary>") {
				_, text, _ = strings.Cut(text, "<session>\n")
			}
			switch {
			case strings.HasPrefix(text, "Generate a title that will help the user recognize this T3 Code thread"),
				strings.HasPrefix(text, "Regenerate the title for an existing T3 Code thread"):
				if _, original, ok := strings.Cut(text, "\nUser message:\n"); ok {
					result.titleKey = taskKey("title", original)
				}
				continue
			case strings.HasPrefix(text, "You generate concise git branch names.\nReturn a JSON object with key: branch."):
				continue
			}
			result.auxiliary = false
			if result.prompts == 1 {
				result.first = item.At
				switch {
				case strings.HasPrefix(item.From, "Agent "):
					brief := item.Text
					if role, task, ok := strings.Cut(brief, " sub-agent for this task.\n\n"); ok && strings.HasPrefix(role, "Act as the ") {
						brief = task
					}
					result.brief = taskKey("agent", brief)
				case result.search:
					result.brief = taskKey("search", item.Text)
				}
			}
			if result.title == "" {
				result.titleKey = taskKey("title", item.Text)
				if strings.HasPrefix(item.Text, "<image name=[Image #") {
					result.title = "Image attachment"
				} else {
					result.title = clip(item.Text, 200)
				}
			}
		case "assistant":
			result.failed = false
			if result.auxiliary && result.titleKey != (hash{}) {
				result.title = clip(ojson.Parse(item.Text).Get("title").String(), 100)
			}
		case "work":
			var key hash
			switch item.Verb {
			case "delegate_task", "spawn_agent", "Agent", "Task":
				key = taskKey("agent", field(ojson.Parse(item.Text), "task", "message", "prompt"))
			case "Searched":
				key = taskKey("search", field(ojson.Parse(item.Text), "query", "q", "search_query"))
			}
			if key != (hash{}) {
				if result.calls == nil {
					result.calls = make(map[hash]string)
				}
				result.calls[key] = item.Target
			}
		}
	}
	result.auxiliary = result.auxiliary && (result.prompts > 0 || out.prediction)
	p.prompts.summaryMu.Lock()
	p.prompts.summaries[conversation] = result
	p.prompts.summaryMu.Unlock()
	return result, nil
}

// Match complete task text, never the clipped title or the time between requests.
func taskKey(kind, text string) hash {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return hash{}
	}
	return blobHash([]byte(kind + "\x00" + clean))
}

type shownConversation struct {
	Earlier  bool                 `json:"earlier,omitempty"`
	Project  string               `json:"project,omitempty"`
	Search   bool                 `json:"search,omitempty"`
	Children []*shownConversation `json:"children,omitempty"`
	session  string
	summary  promptSummary
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	App      string `json:"app"`
	Model    string `json:"model"`
	Prompts  int    `json:"prompts"`
	Updated  int64  `json:"updated"`
}

// threads groups a member's conversations as the list shows them and returns the top-level threads, most recently
// active first. Parents can be older than their children, so the whole tree is resolved at once.
func (p *Pool) threads(member string) ([]*shownConversation, error) {
	var found []*shownConversation
	err := eachRow(context.Background(), p.prompts.db, `SELECT id, session, model, turns, updated FROM conversations WHERE client = ? ORDER BY updated DESC, id DESC`, func(rows *sql.Rows) error {
		var item shownConversation
		errScan := rows.Scan(&item.ID, &item.session, &item.Model, &item.summary.turns, &item.Updated)
		found = append(found, &item)
		return errScan
	}, member)
	if err != nil {
		return nil, err
	}
	sessions := make(map[string]*shownConversation)
	owners := make(map[hash]*shownConversation)
	titles := make(map[hash]string)
	references := make(map[string]string)
	threads := make(map[string]*shownConversation)
	retries := make(map[hash]*shownConversation)
	for _, item := range found {
		summary, errSummary := p.summary(item.ID, item.summary.turns)
		if errSummary != nil {
			return nil, errSummary
		}
		item.summary = summary
		item.Title, item.App, item.Prompts = summary.title, summary.app, summary.prompts
		item.Project = summary.project
		if summary.auxiliary {
			if summary.title != "" && titles[summary.titleKey] == "" {
				titles[summary.titleKey] = summary.title
			}
			continue
		}
		for id, title := range summary.references {
			if references[id] == "" {
				references[id] = title
			}
		}
		if summary.thread != "" && threads[summary.thread] == nil {
			threads[summary.thread] = item
		}
		if item.session != "" {
			sessions[item.session] = item
		}
		for key := range summary.calls {
			if _, exists := owners[key]; exists {
				owners[key] = nil // Multiple threads issued this task.
			} else {
				owners[key] = item
			}
		}
	}
	var roots []*shownConversation
	for _, item := range found {
		if item.summary.auxiliary {
			continue
		}
		if title := references[item.summary.thread]; title != "" {
			item.Title = title
		} else if title := titles[item.summary.titleKey]; title != "" {
			item.Title = title
		}
		// Preserve earlier provider sessions and failed attempts under the active thread.
		previous := threads[item.summary.thread]
		key := item.summary.titleKey
		if previous == nil && item.summary.failed && item.Prompts == 1 {
			if retry := retries[key]; retry != nil && retry.summary.first >= item.summary.first && retry.summary.first-item.summary.first < 60000 {
				previous = retry
			}
		}
		if previous != nil && previous != item {
			item.Earlier = true
			previous.Children = append(previous.Children, item)
			continue
		}
		if key != (hash{}) && !item.summary.failed {
			retries[key] = item
		}
		parent := owners[item.summary.brief]
		if session, _, agent := strings.Cut(item.session, ":agent:"); agent && strings.HasPrefix(session, "claude:") {
			parent = sessions[session]
		}
		if parent != nil && parent.summary.first < item.summary.first {
			if label := parent.summary.calls[item.summary.brief]; label != "" {
				item.Title = label
			}
			item.Search = item.summary.search
			parent.Children = append(parent.Children, item)
			continue
		}
		roots = append(roots, item)
	}
	return roots, nil
}

// promptConversations lists a member's conversations, most recently active first, a page at a time.
func (p *Pool) promptConversations(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	updated, id := int64(math.MaxInt64), int64(math.MaxInt64)
	if before := query.Get("before"); before != "" {
		first, second, _ := strings.Cut(before, "-")
		var errFirst, errSecond error
		updated, errFirst = strconv.ParseInt(first, 10, 64)
		id, errSecond = strconv.ParseInt(second, 10, 64)
		if errFirst != nil || errSecond != nil {
			jsonReply(w, 400, map[string]string{"error": "Invalid cursor"})
			return
		}
	}
	roots, err := p.threads(query.Get("member"))
	if err != nil {
		jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"})
		return
	}
	const page = 30
	conversations := make([]*shownConversation, 0, page+1)
	for _, item := range roots {
		if item.Updated < updated || item.Updated == updated && item.ID < id {
			conversations = append(conversations, item)
		}
		if len(conversations) > page {
			break
		}
	}
	next := ""
	if len(conversations) > page {
		conversations = conversations[:page]
		last := conversations[page-1]
		next = strconv.FormatInt(last.Updated, 10) + "-" + strconv.FormatInt(last.ID, 10)
	}
	jsonReply(w, 200, map[string]any{"conversations": conversations, "next": next})
}

// promptTranscript returns a conversation as one transcript, oldest first, a page of turns at a time.
func (p *Pool) promptTranscript(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	conversation, errConversation := strconv.ParseInt(query.Get("conversation"), 10, 64)
	after := int64(0)
	var errAfter error
	if value := query.Get("after"); value != "" {
		after, errAfter = strconv.ParseInt(value, 10, 64)
	}
	if errConversation != nil || errAfter != nil {
		jsonReply(w, 400, map[string]string{"error": "Invalid request"})
		return
	}
	out, next, err := p.walk(conversation, after, 20)
	if err != nil {
		jsonReply(w, 503, map[string]string{"error": "Prompts unavailable"})
		return
	}
	items := out.items
	if items == nil {
		items = []transcriptItem{}
	}
	jsonReply(w, 200, map[string]any{"items": items, "next": next})
}

// promptImage serves a stored image. Other blobs are never served.
func (p *Pool) promptImage(w http.ResponseWriter, r *http.Request) {
	key, err := hex.DecodeString(r.URL.Query().Get("hash"))
	if err != nil || len(key) != len(hash{}) {
		jsonReply(w, 400, map[string]string{"error": "Invalid image"})
		return
	}
	data, err := p.prompts.blob(key)
	kind := http.DetectContentType(data)
	if err != nil || !strings.HasPrefix(kind, "image/") {
		jsonReply(w, 404, map[string]string{"error": "Not found"})
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(data)
}

// contentKeys remembers what a transcript showed by content, so a message repeated in another form is shown once.
type contentKeys map[hash]bool

func (k contentKeys) keys(message shownMessage) []hash {
	var out []hash
	for _, part := range message.Parts {
		key := message.Role + "\x00" + part.Kind + "\x00" + part.Name + "\x00" + strings.TrimSpace(part.Text)
		if (part.Kind == "call" || part.Kind == "result") && part.ID != "" && !strings.HasPrefix(part.ID, "name:") {
			key = part.Kind + "\x00" + part.ID
		}
		out = append(out, blobHash([]byte(key)))
	}
	return out
}

// fresh reports whether any part of the message is new.
func (k contentKeys) fresh(message shownMessage) bool {
	for _, key := range k.keys(message) {
		if !k[key] {
			return true
		}
	}
	return false
}

func (k contentKeys) remember(message shownMessage) {
	for _, key := range k.keys(message) {
		k[key] = true
	}
}
