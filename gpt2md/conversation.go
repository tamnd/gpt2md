package gpt2md

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/tamnd/gpt2md/pkg/turbostream"
)

// Conversation is one shared conversation, reduced to the shared branch.
type Conversation struct {
	ID       string    `json:"id" kit:"id" table:"id"`
	Title    string    `json:"title" table:"title"`
	Model    string    `json:"model,omitempty" table:"model"`
	Source   string    `json:"source,omitempty" table:"source,url"`
	Created  time.Time `json:"created,omitzero" table:"created"`
	Updated  time.Time `json:"updated,omitzero" table:"-"`
	Messages []Message `json:"messages,omitempty" table:"-"`
	Markdown string    `json:"markdown,omitempty" kit:"body" table:"-"`
}

// Message is one node of the conversation.
type Message struct {
	ID          string    `json:"id" kit:"id" table:"id"`
	Index       int       `json:"index" table:"index"`
	Role        string    `json:"role" table:"role"`
	Author      string    `json:"author,omitempty" table:"-"`
	Recipient   string    `json:"recipient,omitempty" table:"recipient"`
	ContentType string    `json:"content_type" table:"type"`
	Created     time.Time `json:"created,omitzero" table:"-"`
	Model       string    `json:"model,omitempty" table:"-"`
	Hidden      bool      `json:"hidden,omitempty" table:"hidden"`
	Preamble    bool      `json:"preamble,omitempty" table:"-"`
	// Visible reports whether the share page shows the message in the main
	// thread. Render uses it to pick the messages of the default view.
	Visible     bool         `json:"visible" table:"visible"`
	Text        string       `json:"text,omitempty" kit:"body" table:"text,truncate"`
	Language    string       `json:"language,omitempty" table:"-"`
	Images      []Image      `json:"images,omitempty" table:"-"`
	Attachments []Attachment `json:"attachments,omitempty" table:"-"`
	References  []Reference  `json:"references,omitempty" table:"-"`
	Thoughts    []Thought    `json:"thoughts,omitempty" table:"-"`
	// Sources maps the citation ids used by <Cite> tags in the text to the
	// cited pages.
	Sources  map[string]Link `json:"sources,omitempty" table:"-"`
	Duration float64         `json:"duration_sec,omitempty" table:"-"`
}

// Image is an image in a message. URL is set when the image has a public
// address; Pointer holds the internal file reference otherwise.
type Image struct {
	URL     string `json:"url,omitempty"`
	Pointer string `json:"pointer,omitempty"`
	Alt     string `json:"alt,omitempty"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
}

// Attachment is a file the user attached to a message.
type Attachment struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Mime string `json:"mime,omitempty"`
	Size int64  `json:"size,omitempty"`
}

// Reference is one span in the message text that the page replaces with a
// citation chip, an entity name or an image group.
type Reference struct {
	Type    string  `json:"type"`
	Matched string  `json:"matched_text"`
	Start   int     `json:"start_idx"`
	End     int     `json:"end_idx"`
	Alt     string  `json:"alt,omitempty"`
	Name    string  `json:"name,omitempty"`
	Links   []Link  `json:"links,omitempty"`
	Images  []Image `json:"images,omitempty"`
}

// Link is one source of a citation.
type Link struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url"`
}

// Thought is one step of a reasoning summary.
type Thought struct {
	Summary string `json:"summary,omitempty"`
	Content string `json:"content,omitempty"`
}

// ErrNoConversation is returned when the input holds no conversation data.
var ErrNoConversation = errors.New("gpt2md: no conversation found in input")

// Parse reads a share page (HTML) or a JSON document. The JSON can be a
// conversation object as the site serves it, or the decoded loader data of a
// share page.
func Parse(data []byte) (*Conversation, error) {
	t := bytes.TrimSpace(data)
	if len(t) > 0 && (t[0] == '{' || t[0] == '[') {
		return ParseJSON(t)
	}
	return ParseHTML(data)
}

// ParseHTML reads a saved or fetched share page.
func ParseHTML(page []byte) (*Conversation, error) {
	v, err := turbostream.DecodeHTML(page)
	if err != nil {
		if errors.Is(err, turbostream.ErrNoStream) {
			return nil, ErrNoConversation
		}
		return nil, err
	}
	return ParseValue(v)
}

// ParseJSON reads a JSON conversation document.
func ParseJSON(data []byte) (*Conversation, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("gpt2md: json: %w", err)
	}
	return ParseValue(v)
}

// ParseRaw reads a page or JSON document and returns the conversation
// object as decoded, before gpt2md reduces it to its own types.
func ParseRaw(data []byte) (map[string]any, error) {
	var v any
	t := bytes.TrimSpace(data)
	if len(t) > 0 && (t[0] == '{' || t[0] == '[') {
		if err := json.Unmarshal(t, &v); err != nil {
			return nil, fmt.Errorf("gpt2md: json: %w", err)
		}
	} else {
		var err error
		if v, err = turbostream.DecodeHTML(data); err != nil {
			if errors.Is(err, turbostream.ErrNoStream) {
				return nil, ErrNoConversation
			}
			return nil, err
		}
	}
	d := findConversation(v, 0)
	if d == nil {
		return nil, ErrNoConversation
	}
	return d, nil
}

// ParseValue finds the conversation in a decoded value and parses it.
func ParseValue(v any) (*Conversation, error) {
	data := findConversation(v, 0)
	if data == nil {
		return nil, ErrNoConversation
	}
	return parseConversation(data), nil
}

// findConversation returns the first object that looks like a conversation:
// it has a title and either a mapping or a linear_conversation. The search
// prefers the share route's serverResponse.data, and falls back to a walk.
func findConversation(v any, depth int) map[string]any {
	if depth > 12 {
		return nil
	}
	switch x := v.(type) {
	case map[string]any:
		if _, ok := x["mapping"]; ok {
			if _, ok := x["title"]; ok {
				return x
			}
		}
		if _, ok := x["linear_conversation"]; ok {
			return x
		}
		// Look at the likely keys first, then the rest in a fixed order.
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			pi, pj := keyRank(keys[i]), keyRank(keys[j])
			if pi != pj {
				return pi < pj
			}
			return keys[i] < keys[j]
		})
		for _, k := range keys {
			if c := findConversation(x[k], depth+1); c != nil {
				return c
			}
		}
	case []any:
		for _, e := range x {
			if c := findConversation(e, depth+1); c != nil {
				return c
			}
		}
	}
	return nil
}

func keyRank(k string) int {
	switch {
	case k == "loaderData", k == "serverResponse", k == "data":
		return 0
	case strings.HasPrefix(k, "routes/share"):
		return 1
	}
	return 2
}

func parseConversation(d map[string]any) *Conversation {
	c := &Conversation{
		ID:      str(d, "conversation_id"),
		Title:   strings.TrimSpace(str(d, "title")),
		Model:   str(d, "default_model_slug"),
		Created: unix(d["create_time"]),
		Updated: unix(d["update_time"]),
	}
	if c.ID == "" {
		c.ID = str(d, "id")
	}
	nodes := branch(d)
	for _, n := range nodes {
		m, _ := n["message"].(map[string]any)
		if m == nil {
			continue
		}
		msg := parseMessage(m)
		msg.Index = len(c.Messages)
		c.Messages = append(c.Messages, msg)
	}
	return c
}

// branch returns the nodes of the shared branch in order. It uses
// linear_conversation when present, and otherwise walks mapping from
// current_node to the root.
func branch(d map[string]any) []map[string]any {
	var out []map[string]any
	if lc, ok := d["linear_conversation"].([]any); ok && len(lc) > 0 {
		for _, n := range lc {
			if m, ok := n.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	mapping, _ := d["mapping"].(map[string]any)
	if mapping == nil {
		return nil
	}
	cur := str(d, "current_node")
	if cur == "" {
		// No current node: take the leaf reached by following the last child.
		for id, n := range mapping {
			if m, ok := n.(map[string]any); ok && m["parent"] == nil {
				cur = id
				for {
					node, _ := mapping[cur].(map[string]any)
					kids, _ := node["children"].([]any)
					if len(kids) == 0 {
						break
					}
					cur, _ = kids[len(kids)-1].(string)
				}
				break
			}
		}
	}
	seen := map[string]bool{}
	for cur != "" && !seen[cur] {
		seen[cur] = true
		n, _ := mapping[cur].(map[string]any)
		if n == nil {
			break
		}
		out = append(out, n)
		cur, _ = n["parent"].(string)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func parseMessage(m map[string]any) Message {
	author, _ := m["author"].(map[string]any)
	content, _ := m["content"].(map[string]any)
	meta, _ := m["metadata"].(map[string]any)
	msg := Message{
		ID:          str(m, "id"),
		Role:        str(author, "role"),
		Author:      str(author, "name"),
		Recipient:   str(m, "recipient"),
		ContentType: str(content, "content_type"),
		Created:     unix(m["create_time"]),
		Model:       str(meta, "model_slug"),
		Hidden:      truthy(meta["is_visually_hidden_from_conversation"]),
		Preamble:    truthy(meta["is_thinking_preamble_message"]),
		Duration:    num(meta["finished_duration_sec"]),
	}
	if msg.Recipient == "" {
		msg.Recipient = "all"
	}

	switch msg.ContentType {
	case "text", "multimodal_text":
		var texts []string
		for _, p := range list(content["parts"]) {
			switch x := p.(type) {
			case string:
				texts = append(texts, x)
			case map[string]any:
				if img, ok := parseImagePart(x); ok {
					msg.Images = append(msg.Images, img)
				} else if t := str(x, "text"); t != "" {
					texts = append(texts, t)
				}
			}
		}
		msg.Text = strings.Join(texts, "\n\n")
	case "code", "execution_output", "system_error":
		msg.Text = str(content, "text")
		msg.Language = str(content, "language")
	case "thoughts":
		for _, t := range list(content["thoughts"]) {
			if tm, ok := t.(map[string]any); ok {
				msg.Thoughts = append(msg.Thoughts, Thought{Summary: str(tm, "summary"), Content: str(tm, "content")})
			}
		}
	case "reasoning_recap":
		msg.Text = str(content, "content")
	case "tether_quote":
		msg.Text = str(content, "text")
	case "tether_browsing_display":
		msg.Text = str(content, "result")
	default:
		msg.Text = str(content, "text")
	}

	for _, a := range list(meta["attachments"]) {
		if am, ok := a.(map[string]any); ok {
			msg.Attachments = append(msg.Attachments, Attachment{
				ID: str(am, "id"), Name: str(am, "name"), Mime: str(am, "mime_type"), Size: int64(num(am["size"])),
			})
		}
	}
	for _, r := range list(meta["content_references"]) {
		if rm, ok := r.(map[string]any); ok {
			msg.References = append(msg.References, parseReference(rm))
		}
	}

	msg.Sources = parseSources(meta)
	msg.Visible = isVisible(msg)
	return msg
}

// isVisible applies the rules of the share page's main thread: user messages
// and final assistant answers addressed to the reader, minus hidden
// fragments, system context and status preambles.
func isVisible(m Message) bool {
	if m.Hidden || m.Preamble {
		return false
	}
	switch m.Role {
	case "user":
		return m.ContentType == "text" || m.ContentType == "multimodal_text"
	case "assistant":
		if m.Recipient != "all" {
			return false
		}
		return m.ContentType == "text" || m.ContentType == "multimodal_text"
	}
	return false
}

func parseImagePart(x map[string]any) (Image, bool) {
	if str(x, "content_type") != "image_asset_pointer" {
		return Image{}, false
	}
	img := Image{
		Pointer: str(x, "asset_pointer"),
		Width:   int(num(x["width"])),
		Height:  int(num(x["height"])),
	}
	if md, ok := x["metadata"].(map[string]any); ok {
		if dalle, ok := md["dalle"].(map[string]any); ok {
			img.Alt = str(dalle, "prompt")
		}
	}
	for _, k := range []string{"download_url", "url"} {
		if u := str(x, k); strings.HasPrefix(u, "http") {
			img.URL = u
		}
	}
	return img, true
}

func parseReference(r map[string]any) Reference {
	ref := Reference{
		Type:    str(r, "type"),
		Matched: str(r, "matched_text"),
		Start:   int(num(r["start_idx"])),
		End:     int(num(r["end_idx"])),
		Alt:     str(r, "alt"),
		Name:    str(r, "name"),
	}
	addLink := func(m map[string]any) {
		u := str(m, "url")
		if u == "" {
			return
		}
		ref.Links = append(ref.Links, Link{Title: strings.TrimSpace(str(m, "title")), URL: u})
	}
	for _, it := range list(r["items"]) {
		if m, ok := it.(map[string]any); ok {
			addLink(m)
		}
	}
	if ref.Type == "webpage" {
		addLink(r)
	}
	for _, it := range list(r["images"]) {
		if m, ok := it.(map[string]any); ok {
			u := str(m, "content_url")
			if u == "" {
				u = str(m, "url")
			}
			if u == "" {
				u = str(m, "thumbnail_url")
			}
			if u != "" {
				ref.Images = append(ref.Images, Image{URL: u, Alt: str(m, "title")})
			}
		}
	}
	return ref
}

// parseSources collects the citation targets of the generated UI metadata.
// Each component result holds either a list of items with a ref_id, or a
// single link with a refid.
func parseSources(meta map[string]any) map[string]Link {
	dil, _ := meta["model_dil_v2"].(map[string]any)
	app, _ := dil["appData"].(map[string]any)
	gen, _ := app["opGenui"].(map[string]any)
	results, _ := gen["componentResults"].(map[string]any)
	out := map[string]Link{}
	add := func(id string, m map[string]any) {
		u := str(m, "url")
		if id == "" || u == "" {
			return
		}
		if _, ok := out[id]; ok {
			return
		}
		label := str(m, "source_label")
		if label == "" {
			label = str(m, "domain")
		}
		out[id] = Link{Title: label, URL: u}
	}
	for _, r := range results {
		rm, _ := r.(map[string]any)
		st, _ := rm["state"].(map[string]any)
		if st == nil {
			continue
		}
		add(str(st, "refid"), st)
		for _, it := range list(st["items"]) {
			if im, ok := it.(map[string]any); ok {
				add(str(im, "ref_id"), im)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// --- small helpers for walking decoded JSON ---

func str(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	s, _ := m[k].(string)
	return s
}

func num(v any) float64 {
	f, _ := v.(float64)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func truthy(v any) bool {
	b, _ := v.(bool)
	return b
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func unix(v any) time.Time {
	switch x := v.(type) {
	case float64:
		if x <= 0 {
			return time.Time{}
		}
		sec, frac := math.Modf(x)
		return time.Unix(int64(sec), int64(frac*1e9)).UTC()
	case time.Time:
		return x.UTC()
	}
	return time.Time{}
}
