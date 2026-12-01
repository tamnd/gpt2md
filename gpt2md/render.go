package gpt2md

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tamnd/gpt2md/pkg/genui"
	"github.com/tamnd/gpt2md/pkg/mdmath"
)

// RenderOptions controls the Markdown document.
type RenderOptions struct {
	// All renders tool calls, tool output, reasoning summaries and status
	// lines in collapsed <details> blocks next to the answers.
	All bool
	// Math is "dollars" (rewrite \( \) and \[ \] to $ and $$) or "keep".
	Math string
	// FrontMatter writes a YAML block with the title, source and dates.
	FrontMatter bool
	// HeadingLevel is the level of the role headings (1 to 5).
	HeadingLevel int
	// ShiftHeadings demotes the headings inside a message so that they nest
	// under the role heading.
	ShiftHeadings bool
	// Number numbers the turns ("1. User", "2. Assistant").
	Number bool
	// TOC writes a list of links to the turns after the title. It turns on
	// Number so that every heading has a distinct anchor.
	TOC bool
	// UserLabel and AssistantLabel are the role heading texts.
	UserLabel      string
	AssistantLabel string
	// Figure receives each chart of a generated widget as an SVG document
	// and returns the Markdown that shows it. When nil the SVG is inlined.
	Figure func(svg string) string `json:"-"`
	// OnWidgetError is called when a widget cannot be rendered; the widget
	// source is kept in a code block.
	OnWidgetError func(err error) `json:"-"`
	// MaxToolOutput caps the length of a tool output block in All mode. Zero
	// means 20000 bytes; a negative value means no cap.
	MaxToolOutput int
}

// DefaultRenderOptions returns the options of the plain gpt2md command.
func DefaultRenderOptions() RenderOptions {
	return RenderOptions{
		Math:           "dollars",
		FrontMatter:    true,
		HeadingLevel:   2,
		ShiftHeadings:  true,
		UserLabel:      "User",
		AssistantLabel: "Assistant",
	}
}

func (o *RenderOptions) fill() {
	d := DefaultRenderOptions()
	if o.Math == "" {
		o.Math = d.Math
	}
	if o.HeadingLevel < 1 || o.HeadingLevel > 5 {
		o.HeadingLevel = d.HeadingLevel
	}
	if o.UserLabel == "" {
		o.UserLabel = d.UserLabel
	}
	if o.AssistantLabel == "" {
		o.AssistantLabel = d.AssistantLabel
	}
	if o.MaxToolOutput == 0 {
		o.MaxToolOutput = 20000
	}
	if o.TOC {
		o.Number = true
	}
}

// turn is a run of messages from one side of the conversation.
type turn struct {
	user bool
	msgs []Message
}

// Selected returns the messages that Render writes with these options.
func (c *Conversation) Selected(o RenderOptions) []Message {
	var out []Message
	for _, m := range c.Messages {
		if m.Visible || (o.All && extra(m)) {
			out = append(out, m)
		}
	}
	return out
}

// extra reports whether m is shown in All mode beside the visible messages.
// System prompts, saved context and the hidden streaming fragments of an
// answer (whose text is repeated in the final answer) are never shown.
func extra(m Message) bool {
	switch m.Role {
	case "system":
		return false
	case "user":
		return false
	}
	switch m.ContentType {
	case "model_editable_context", "user_editable_context":
		return false
	}
	if m.Role == "assistant" && m.Recipient == "all" && m.Hidden && !m.Preamble &&
		(m.ContentType == "text" || m.ContentType == "multimodal_text") {
		return false
	}
	return true
}

func (c *Conversation) turns(o RenderOptions) []turn {
	var out []turn
	for _, m := range c.Selected(o) {
		user := m.Role == "user"
		if len(out) == 0 || out[len(out)-1].user != user {
			out = append(out, turn{user: user})
		}
		out[len(out)-1].msgs = append(out[len(out)-1].msgs, m)
	}
	// Drop turns that render to nothing, such as an assistant turn with only
	// empty messages.
	keep := out[:0]
	for _, t := range out {
		for _, m := range t.msgs {
			if strings.TrimSpace(m.Text) != "" || len(m.Images) > 0 || len(m.Attachments) > 0 || len(m.Thoughts) > 0 {
				keep = append(keep, t)
				break
			}
		}
	}
	return keep
}

// Render writes the conversation as a Markdown document.
func Render(c *Conversation, o RenderOptions) string {
	o.fill()
	var b strings.Builder
	turns := c.turns(o)

	if o.FrontMatter {
		b.WriteString("---\n")
		fmt.Fprintf(&b, "title: %s\n", strconv.Quote(c.Title))
		if c.Source != "" {
			fmt.Fprintf(&b, "source: %s\n", c.Source)
		}
		if c.ID != "" {
			fmt.Fprintf(&b, "conversation_id: %s\n", c.ID)
		}
		if c.Model != "" {
			fmt.Fprintf(&b, "model: %s\n", c.Model)
		}
		if !c.Created.IsZero() {
			fmt.Fprintf(&b, "created: %s\n", c.Created.Format(time.RFC3339))
		}
		if !c.Updated.IsZero() {
			fmt.Fprintf(&b, "updated: %s\n", c.Updated.Format(time.RFC3339))
		}
		fmt.Fprintf(&b, "turns: %d\n", len(turns))
		b.WriteString("---\n\n")
	}

	title := c.Title
	if title == "" {
		title = "Conversation"
	}
	b.WriteString("# " + title + "\n\n")

	hashes := strings.Repeat("#", o.HeadingLevel)
	label := func(i int, t turn) string {
		l := o.AssistantLabel
		if t.user {
			l = o.UserLabel
		}
		if o.Number {
			return fmt.Sprintf("%d. %s", i+1, l)
		}
		return l
	}
	if o.TOC {
		for i, t := range turns {
			l := label(i, t)
			fmt.Fprintf(&b, "- [%s](#%s)\n", l, slug(l))
		}
		b.WriteString("\n")
	}

	for i, t := range turns {
		fmt.Fprintf(&b, "%s %s\n\n", hashes, label(i, t))
		for _, m := range t.msgs {
			var part string
			if m.Visible {
				part = m.markdown(o)
			} else {
				part = m.details(o)
			}
			if strings.TrimSpace(part) == "" {
				continue
			}
			b.WriteString(strings.TrimRight(part, "\n") + "\n\n")
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// Markdown returns the cleaned body of the message with the default options.
func (m Message) Markdown() string {
	return m.markdown(DefaultRenderOptions())
}

func (m Message) markdown(o RenderOptions) string {
	o.fill()
	text := CleanText(m.Text, m.References)
	text = genui.Convert(text, genui.Options{
		Figure:  o.Figure,
		OnError: o.OnWidgetError,
		Cite: func(id string) (string, string) {
			l, ok := m.Sources[id]
			if !ok {
				return "", ""
			}
			label := l.Title
			if label == "" {
				label = hostOf(l.URL)
			}
			return label, StripTracking(l.URL)
		},
	})
	if o.Math == "dollars" {
		text = mdmath.ToDollars(text)
	}
	if o.ShiftHeadings {
		text = shiftHeadings(text, o.HeadingLevel+1)
	}
	text = tidy(text)

	var b strings.Builder
	b.WriteString(text)
	for _, img := range m.Images {
		b.WriteString("\n\n" + img.markdown())
	}
	for _, a := range m.Attachments {
		b.WriteString("\n\n> Attachment: " + a.Name)
		var info []string
		if a.Mime != "" {
			info = append(info, a.Mime)
		}
		if a.Size > 0 {
			info = append(info, humanSize(a.Size))
		}
		if len(info) > 0 {
			b.WriteString(" (" + strings.Join(info, ", ") + ")")
		}
	}
	return strings.TrimSpace(b.String())
}

func (img Image) markdown() string {
	alt := strings.ReplaceAll(strings.TrimSpace(img.Alt), "\n", " ")
	alt = strings.NewReplacer("[", "", "]", "").Replace(alt)
	if img.URL != "" {
		if alt == "" {
			alt = "image"
		}
		return "![" + alt + "](" + img.URL + ")"
	}
	s := "> Image: " + strings.TrimPrefix(strings.TrimPrefix(img.Pointer, "file-service://"), "sediment://")
	if img.Width > 0 && img.Height > 0 {
		s += fmt.Sprintf(" (%dx%d)", img.Width, img.Height)
	}
	if alt != "" {
		s += ". Prompt: " + alt
	}
	return s
}

// details renders a message that is not part of the main thread as a
// collapsed block.
func (m Message) details(o RenderOptions) string {
	var summary, body string
	switch {
	case m.Preamble:
		return "> " + strings.ReplaceAll(strings.TrimSpace(CleanText(m.Text, m.References)), "\n", "\n> ")
	case m.ContentType == "thoughts":
		summary = "Reasoning"
		var parts []string
		for _, t := range m.Thoughts {
			p := strings.TrimSpace(t.Content)
			if s := strings.TrimSpace(t.Summary); s != "" {
				p = "**" + s + "**\n\n" + p
			}
			if p != "" {
				parts = append(parts, p)
			}
		}
		body = strings.Join(parts, "\n\n")
		if o.Math == "dollars" {
			body = mdmath.ToDollars(body)
		}
	case m.ContentType == "reasoning_recap":
		return "*" + strings.TrimSpace(m.Text) + "*"
	case m.Role == "tool":
		summary = "Tool output"
		if m.Author != "" {
			summary += ": " + m.Author
		}
		body = fence(capText(CleanText(m.Text, m.References), o.MaxToolOutput), "text")
	case m.Role == "assistant" && m.Recipient != "all":
		summary = "Tool call: " + m.Recipient
		lang := m.Language
		if lang == "" || lang == "unknown" {
			lang = guessLang(m.Text)
		}
		body = fence(m.Text, lang)
	default:
		summary = m.Role + " " + m.ContentType
		body = fence(m.Text, "text")
	}
	if strings.TrimSpace(body) == "" {
		return ""
	}
	return "<details>\n<summary>" + summary + "</summary>\n\n" + strings.TrimSpace(body) + "\n\n</details>"
}

func guessLang(s string) string {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		return "json"
	}
	return "text"
}

func capText(s string, n int) string {
	if n < 0 || len(s) <= n {
		return s
	}
	cut := strings.LastIndexByte(s[:n], '\n')
	if cut < n/2 {
		cut = n
	}
	return s[:cut] + fmt.Sprintf("\n[... %d more bytes]", len(s)-cut)
}

// fence wraps s in a code fence that is longer than any backtick run in s.
func fence(s, lang string) string {
	s = strings.Trim(s, "\n")
	if strings.TrimSpace(s) == "" {
		return ""
	}
	longest := 0
	for i := 0; i < len(s); {
		if s[i] == '`' {
			n := run(s, i, '`')
			longest = max(longest, n)
			i += n
			continue
		}
		i++
	}
	f := strings.Repeat("`", max(3, longest+1))
	return f + lang + "\n" + s + "\n" + f
}

func run(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

var (
	markerRE    = regexp.MustCompile("\uE200[^\uE201]*\uE201")
	markerChars = strings.NewReplacer("\uE200", "", "\uE201", "", "\uE202", "", "\uE203", "", "\uE204", "", "\uE205", "", "\uE206", "")
	oldCiteRE   = regexp.MustCompile(`【[^】]*†[^】]*】`)
	urlRE       = regexp.MustCompile(`https?://[^\s<>"'()\[\]]+`)
)

// CleanText replaces the reference spans in text, removes the leftover
// citation markers, and strips tracking parameters from every URL.
func CleanText(text string, refs []Reference) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = applyReferences(text, refs)
	text = markerRE.ReplaceAllString(text, "")
	text = markerChars.Replace(text)
	text = oldCiteRE.ReplaceAllString(text, "")
	text = urlRE.ReplaceAllStringFunc(text, StripTracking)
	return text
}

// applyReferences replaces each reference span by its Markdown form. A span
// is located by its rune offsets when the text there matches; otherwise the
// first occurrence of the matched text is used, unless the matched text is
// only white space (such spans are left alone, since a guess could land on
// any space in the text).
func applyReferences(text string, refs []Reference) string {
	if len(refs) == 0 {
		return text
	}
	sorted := append([]Reference(nil), refs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Start > sorted[j].Start })
	runes := []rune(text)
	var fallback []Reference
	for _, r := range sorted {
		if r.Matched == "" {
			continue
		}
		mr := []rune(r.Matched)
		if r.Start >= 0 && r.Start+len(mr) <= len(runes) && string(runes[r.Start:r.Start+len(mr)]) == r.Matched {
			repl := []rune(r.replacement())
			runes = append(runes[:r.Start], append(repl, runes[r.Start+len(mr):]...)...)
			continue
		}
		fallback = append(fallback, r)
	}
	text = string(runes)
	for _, r := range fallback {
		if strings.TrimSpace(r.Matched) == "" {
			continue
		}
		text = strings.Replace(text, r.Matched, r.replacement(), 1)
	}
	return text
}

// replacement is the Markdown that stands for a reference span.
func (r Reference) replacement() string {
	switch r.Type {
	case "sources_footnote", "hidden":
		return ""
	case "entity":
		if r.Name != "" {
			return r.Name
		}
	case "image_group":
		var parts []string
		for _, img := range r.Images {
			parts = append(parts, img.markdown())
		}
		if len(parts) > 0 {
			return "\n\n" + strings.Join(parts, " ") + "\n\n"
		}
		return ""
	}
	if len(r.Links) > 0 {
		var parts []string
		for _, l := range r.Links {
			t := l.Title
			if t == "" {
				t = hostOf(l.URL)
			}
			t = strings.NewReplacer("[", "(", "]", ")").Replace(t)
			parts = append(parts, "["+t+"]("+StripTracking(l.URL)+")")
		}
		return " (" + strings.Join(parts, "; ") + ")"
	}
	return r.Alt
}

func hostOf(u string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimPrefix(s, "www.")
}

// StripTracking removes utm_* parameters from a URL and drops a query that
// is left empty. The order of the other parameters is kept.
func StripTracking(u string) string {
	q := strings.IndexByte(u, '?')
	if q < 0 {
		return u
	}
	base, rest := u[:q], u[q+1:]
	frag := ""
	if h := strings.IndexByte(rest, '#'); h >= 0 {
		rest, frag = rest[:h], rest[h:]
	}
	var keep []string
	for p := range strings.SplitSeq(rest, "&") {
		if p == "" || strings.HasPrefix(strings.ToLower(p), "utm_") {
			continue
		}
		keep = append(keep, p)
	}
	if len(keep) == 0 {
		return base + frag
	}
	return base + "?" + strings.Join(keep, "&") + frag
}

var headingRE = regexp.MustCompile(`^( {0,3})(#{1,6})(\s)`)

// shiftHeadings demotes the ATX headings outside code fences so that the
// highest one sits at level top. Levels are capped at 6.
func shiftHeadings(s string, top int) string {
	lines := strings.Split(s, "\n")
	minLevel := 7
	walkProse(lines, func(i int) {
		if m := headingRE.FindStringSubmatch(lines[i]); m != nil {
			minLevel = min(minLevel, len(m[2]))
		}
	})
	if minLevel > 6 || minLevel >= top {
		return s
	}
	delta := top - minLevel
	walkProse(lines, func(i int) {
		if m := headingRE.FindStringSubmatch(lines[i]); m != nil {
			lvl := min(6, len(m[2])+delta)
			lines[i] = m[1] + strings.Repeat("#", lvl) + lines[i][len(m[1])+len(m[2]):]
		}
	})
	return strings.Join(lines, "\n")
}

// walkProse calls f with the index of every line that is outside a code
// fence and outside a $$ display block.
func walkProse(lines []string, f func(int)) {
	fenceMark := ""
	math := false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if fenceMark != "" {
			if strings.HasPrefix(t, fenceMark) && strings.Trim(t, fenceMark[:1]) == "" {
				fenceMark = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenceMark = t[:run(t, 0, t[0])]
			continue
		}
		if t == "$$" {
			math = !math
			continue
		}
		if math {
			continue
		}
		f(i)
	}
}

// tidy trims trailing spaces and collapses runs of blank lines outside code
// fences. A trailing pair of spaces (a hard line break) is kept.
func tidy(s string) string {
	lines := strings.Split(s, "\n")
	prose := make([]bool, len(lines))
	walkProse(lines, func(i int) { prose[i] = true })
	var out []string
	blank := 0
	for i, l := range lines {
		if prose[i] {
			trimmed := strings.TrimRight(l, " \t")
			if strings.HasSuffix(l, "  ") && trimmed != "" && !strings.HasSuffix(l, "   ") {
				trimmed += "  "
			}
			l = trimmed
			if l == "" {
				blank++
				if blank > 1 {
					continue
				}
			} else {
				blank = 0
			}
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	return strings.Trim(strings.Join(out, "\n"), "\n")
}

// slug is the GitHub heading anchor for a heading text.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		case r > 127:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
