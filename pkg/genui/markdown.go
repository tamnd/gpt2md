package genui

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Options controls the conversion.
type Options struct {
	// Figure receives each evaluated svg element as a standalone SVG document
	// and returns the Markdown that stands for it, for example an image link
	// to a saved file. When nil, the SVG is inlined as an HTML block.
	Figure func(svg string) string
	// Cite resolves a citation id to a link. When nil, or when it returns an
	// empty URL, the citation is dropped.
	Cite func(id string) (label, url string)
	// OnError is called when a widget cannot be parsed or evaluated. The
	// widget source is then kept in a code block. It may be nil.
	OnError func(err error)
}

// widgetTags are the tags that start a widget block at the beginning of a
// line. Common HTML that Markdown passes through (details, div, img) is not
// in the list, so it is left alone.
var widgetTags = map[string]bool{
	"card": true, "grid": true, "box": true, "row": true, "column": true, "stack": true,
	"svg": true, "table": true, "title": true, "caption": true, "text": true,
	"divider": true, "slider": true, "tabs": true, "chart": true, "list": true,
}

var citeRE = regexp.MustCompile(`<Cite\s+(refs?)=(\{(?:[^{}]|\{[^{}]*\})*\}|"[^"]*")\s*/>`)

// Convert rewrites every widget block and citation tag in a Markdown text.
// Fenced code blocks are left as they are.
func Convert(md string, opt Options) string {
	md = convertCites(md, opt)
	lines := strings.SplitAfter(md, "\n")
	var out strings.Builder
	fence := ""
	var body []string // pending {@body ...} statements
	var bodySrc strings.Builder
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		t := strings.TrimLeft(line, " ")
		indent := len(line) - len(t)
		if fence != "" {
			out.WriteString(line)
			if closesFence(line, fence) {
				fence = ""
			}
			continue
		}
		if f := openFence(t); f != "" && indent <= 3 {
			fence = f
			out.WriteString(line)
			continue
		}
		if indent <= 3 && strings.HasPrefix(t, "{@body") {
			// A statement can span lines; read up to its closing brace.
			rest := strings.Join(lines[i:], "")
			off := len(line) - len(t)
			end, err := matchBrace(rest, off)
			if err != nil {
				out.WriteString(line)
				continue
			}
			stmt := strings.TrimSpace(rest[off+len("{@body") : end])
			body = append(body, stmt)
			bodySrc.WriteString(rest[:end+1] + "\n")
			i += strings.Count(rest[:end+1], "\n")
			continue
		}
		if indent <= 3 && isWidgetStart(t) {
			rest := strings.Join(lines[i:], "")
			p := &parser{s: rest, pos: indent}
			var e elemT
			var err error
			if e, err = p.parseElement(); err == nil {
				consumed := rest[:p.pos]
				i += strings.Count(consumed, "\n")
				// Keep the rest of the last line, if any.
				tail := ""
				if nl := strings.IndexByte(rest[p.pos:], '\n'); nl >= 0 {
					tail = rest[p.pos : p.pos+nl]
				} else {
					tail = rest[p.pos:]
				}
				md, rerr := render(e, body, opt)
				if rerr != nil {
					if opt.OnError != nil {
						opt.OnError(rerr)
					}
					md = "```svelte\n" + bodySrc.String() + consumed + "\n```"
				}
				out.WriteString(strings.TrimRight(md, "\n") + "\n")
				if strings.TrimSpace(tail) != "" {
					out.WriteString(strings.TrimSpace(tail) + "\n")
				}
				body = nil
				bodySrc.Reset()
				continue
			}
			if opt.OnError != nil {
				opt.OnError(err)
			}
		}
		if len(body) > 0 && strings.TrimSpace(line) != "" {
			// Statements with no widget after them: keep them visible.
			out.WriteString(bodySrc.String())
			body = nil
			bodySrc.Reset()
		}
		out.WriteString(line)
	}
	if len(body) > 0 {
		out.WriteString(bodySrc.String())
	}
	return out.String()
}

func isWidgetStart(t string) bool {
	if !strings.HasPrefix(t, "<") {
		return false
	}
	n := 1
	for n < len(t) && isNameByte(t[n]) {
		n++
	}
	return widgetTags[t[1:n]]
}

func convertCites(md string, opt Options) string {
	return citeRE.ReplaceAllStringFunc(md, func(s string) string {
		m := citeRE.FindStringSubmatch(s)
		raw := m[2]
		var ids []string
		if strings.HasPrefix(raw, "\"") {
			ids = []string{strings.Trim(raw, "\"")}
		} else {
			inner := strings.TrimSpace(raw[1 : len(raw)-1])
			if err := json.Unmarshal([]byte(inner), &ids); err != nil {
				var one string
				if json.Unmarshal([]byte(inner), &one) == nil {
					ids = []string{one}
				}
			}
		}
		if opt.Cite == nil {
			return ""
		}
		var links []string
		seen := map[string]bool{}
		for _, id := range ids {
			label, u := opt.Cite(id)
			if u == "" || seen[u] {
				continue
			}
			seen[u] = true
			if label == "" {
				label = "source"
			}
			links = append(links, "["+label+"]("+u+")")
		}
		if len(links) == 0 {
			return ""
		}
		return "(" + strings.Join(links, ", ") + ")"
	})
}

// render evaluates one widget and writes it as Markdown.
func render(e elemT, body []string, opt Options) (string, error) {
	ev, err := newEvaluator(body)
	if err != nil {
		return "", err
	}
	nodes, err := ev.build([]tmpl{e}, nil)
	if err != nil {
		return "", err
	}
	r := &renderer{opt: opt}
	var blocks []string
	for _, n := range nodes {
		blocks = append(blocks, r.blocks(n)...)
	}
	if r.interactive {
		blocks = append(blocks, "*Interactive in the original. Shown at the initial setting.*")
	}
	return joinBlocks(blocks), nil
}

type renderer struct {
	opt         Options
	interactive bool
}

// joinBlocks separates blocks with a blank line, but keeps list items
// together.
func joinBlocks(blocks []string) string {
	var b strings.Builder
	for i, s := range blocks {
		if s == "" {
			continue
		}
		if b.Len() > 0 {
			prevList := strings.HasPrefix(blocks[i-1], "- ")
			if prevList && strings.HasPrefix(s, "- ") {
				b.WriteString("\n")
			} else {
				b.WriteString("\n\n")
			}
		}
		b.WriteString(s)
	}
	return b.String()
}

var inlineTags = map[string]bool{
	"title": true, "caption": true, "text": true, "label": true, "math": true, "icon": true,
	"spacer": true, "badge": true, "a": true, "b": true, "strong": true, "em": true, "i": true,
	"code": true, "span": true, "tag": true, "kbd": true,
}

func (r *renderer) hasBlockKid(n *Node) bool {
	for _, k := range n.Kids {
		if k.Tag == "" || inlineTags[k.Tag] {
			continue
		}
		if k.Tag == "row" && !r.hasBlockKid(k) {
			continue
		}
		if k.Tag == "box" && !r.hasBlockKid(k) {
			continue
		}
		return true
	}
	return false
}

// blocks renders a node in block context.
func (r *renderer) blocks(n *Node) []string {
	if n.Tag == "" {
		if s := collapse(n.Text); s != "" {
			return []string{s}
		}
		return nil
	}
	switch n.Tag {
	case "svg":
		if f := r.figure(n); f != "" {
			return []string{f}
		}
		return nil
	case "table":
		return []string{r.table(n)}
	case "grid":
		var out []string
		for _, k := range n.Kids {
			if k.Tag == "" && collapse(k.Text) == "" {
				continue
			}
			if contains(k, "svg", "table", "grid", "card-list") {
				out = append(out, r.blocks(k)...)
				continue
			}
			if s := r.inline(k); s != "" {
				out = append(out, "- "+s)
			}
		}
		return out
	case "slider", "select", "toggle", "button", "input", "tabs-list":
		r.interactive = true
		return nil
	case "divider", "spacer":
		return nil
	}
	if inlineTags[n.Tag] || !r.hasBlockKid(n) {
		if s := r.inline(n); s != "" {
			return []string{s}
		}
		return nil
	}
	// A container with block children: inline runs become one line each.
	var out []string
	var run []*Node
	flush := func() {
		if len(run) > 0 {
			if s := r.inline(&Node{Tag: "span", Kids: run}); s != "" {
				out = append(out, s)
			}
			run = nil
		}
	}
	for _, k := range n.Kids {
		if k.Tag == "" || inlineTags[k.Tag] {
			run = append(run, k)
			continue
		}
		flush()
		out = append(out, r.blocks(k)...)
	}
	flush()
	return out
}

// contains reports whether n has a descendant with one of the tags.
func contains(n *Node, tags ...string) bool {
	for _, k := range n.Kids {
		for _, t := range tags {
			if k.Tag == t {
				return true
			}
		}
		if contains(k, tags...) {
			return true
		}
	}
	return false
}

var arrows = map[string]string{
	"arrow-down": "↓", "arrow-up": "↑", "arrow-right": "→", "arrow-left": "←",
	"chevron-down": "↓", "chevron-right": "→", "check": "✓", "x": "✗", "close": "✗",
}

// inline renders a node as one line of Markdown.
func (r *renderer) inline(n *Node) string {
	if n.Tag == "" {
		return n.Text
	}
	switch n.Tag {
	case "svg":
		return r.figure(n)
	case "math":
		v, _ := n.Get("value")
		if v == "" {
			v = r.text(n)
		}
		if _, ok := n.Get("display"); ok {
			return "$$" + v + "$$"
		}
		return "$" + v + "$"
	case "icon":
		name, _ := n.Get("name")
		return arrows[name]
	case "spacer", "divider":
		return " "
	case "slider", "select", "toggle", "button", "input":
		r.interactive = true
		return ""
	}
	var b strings.Builder
	for i, k := range n.Kids {
		switch {
		case k.Tag == "":
			b.WriteString(k.Text)
		case k.Tag == "spacer" && n.Tag == "row" && i > 0 && i < len(n.Kids)-1:
			// A spacer pushes a value to the far side of its label.
			b.WriteString("\x00")
		default:
			b.WriteString(" " + r.inline(k) + " ")
		}
	}
	s := collapse(b.String())
	s = strings.ReplaceAll(s, " \x00", "\x00")
	s = strings.ReplaceAll(s, "\x00 ", "\x00")
	if strings.HasPrefix(s, "\x00") || strings.HasSuffix(s, "\x00") {
		s = strings.Trim(s, "\x00")
	}
	s = strings.ReplaceAll(s, "\x00", ": ")
	if s == "" {
		return ""
	}
	switch n.Tag {
	case "title", "b", "strong":
		if !strings.HasPrefix(s, "**") {
			s = "**" + s + "**"
		}
	case "caption", "em", "i":
		if !strings.HasPrefix(s, "*") && !strings.HasPrefix(s, "$") {
			s = "*" + s + "*"
		}
	case "code":
		s = "`" + s + "`"
	}
	return s
}

// text returns the plain text of a node.
func (r *renderer) text(n *Node) string {
	if n.Tag == "" {
		return n.Text
	}
	var b strings.Builder
	for _, k := range n.Kids {
		b.WriteString(r.text(k))
	}
	return b.String()
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// table renders table, table-row and table-cell (or tr, th, td) elements as
// a Markdown table whose first row is the header.
func (r *renderer) table(n *Node) string {
	var rows [][]string
	var walk func(*Node)
	walk = func(x *Node) {
		for _, k := range x.Kids {
			switch k.Tag {
			case "table-row", "tr":
				var cells []string
				for _, c := range k.Kids {
					if c.Tag == "" {
						continue
					}
					s := r.inline(c)
					s = strings.ReplaceAll(s, "|", `\|`)
					cells = append(cells, s)
				}
				rows = append(rows, cells)
			case "":
			default:
				walk(k)
			}
		}
	}
	walk(n)
	if len(rows) == 0 {
		return ""
	}
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	var b strings.Builder
	line := func(cells []string) {
		for len(cells) < width {
			cells = append(cells, "")
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	line(rows[0])
	sep := make([]string, width)
	for i := range sep {
		sep[i] = "---"
	}
	line(sep)
	for _, row := range rows[1:] {
		line(row)
	}
	return strings.TrimRight(b.String(), "\n")
}

// svgCamel lists the SVG attributes that keep their camel case.
var svgCamel = map[string]bool{
	"viewBox": true, "preserveAspectRatio": true, "gradientTransform": true, "gradientUnits": true,
	"patternUnits": true, "patternTransform": true, "markerWidth": true, "markerHeight": true,
	"markerUnits": true, "refX": true, "refY": true, "textLength": true, "lengthAdjust": true,
	"pathLength": true, "stdDeviation": true, "baseFrequency": true, "numOctaves": true,
	"clipPathUnits": true, "maskUnits": true, "maskContentUnits": true, "startOffset": true,
	"spreadMethod": true, "attributeName": true, "repeatCount": true,
}

func kebab(name string) string {
	if svgCamel[name] {
		return name
	}
	switch name {
	case "className":
		return "class"
	case "xlinkHref":
		return "xlink:href"
	}
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('-')
			b.WriteByte(c + 'a' - 'A')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// SVG serializes an evaluated svg element as a standalone SVG document. A
// percentage width is replaced by the view box size so that the file has a
// natural size when it is shown as an image.
func SVG(n *Node) string {
	var b strings.Builder
	writeSVG(&b, n, true)
	return b.String()
}

func writeSVG(b *strings.Builder, n *Node, root bool) {
	if n.Tag == "" {
		b.WriteString(html.EscapeString(n.Text))
		return
	}
	b.WriteString("<" + n.Tag)
	attrs := n.Attrs
	if root {
		vb, _ := n.Get("viewBox")
		f := strings.Fields(strings.ReplaceAll(vb, ",", " "))
		var w, h string
		if len(f) == 4 {
			w, h = f[2], f[3]
		}
		var kept []Attr
		hasFont := false
		for _, a := range attrs {
			if (a.Name == "width" || a.Name == "height") && strings.HasSuffix(a.Value, "%") {
				continue
			}
			if a.Name == "fontFamily" || a.Name == "font-family" {
				hasFont = true
			}
			kept = append(kept, a)
		}
		attrs = kept
		b.WriteString(` xmlns="http://www.w3.org/2000/svg"`)
		if _, ok := n.Get("width"); (!ok || strings.HasSuffix(mustGet(n, "width"), "%")) && w != "" {
			b.WriteString(` width="` + w + `" height="` + h + `"`)
		}
		if !hasFont {
			b.WriteString(` font-family="system-ui, sans-serif"`)
		}
	}
	for _, a := range attrs {
		if strings.HasPrefix(a.Name, "on") && len(a.Name) > 2 && a.Name[2] >= 'A' && a.Name[2] <= 'Z' {
			continue // event handler
		}
		fmt.Fprintf(b, ` %s="%s"`, kebab(a.Name), html.EscapeString(a.Value))
	}
	if len(n.Kids) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteString(">")
	for _, k := range n.Kids {
		if k.Tag == "" {
			t := collapse(k.Text)
			if t == "" {
				continue
			}
			b.WriteString(html.EscapeString(t))
			continue
		}
		writeSVG(b, k, false)
	}
	b.WriteString("</" + n.Tag + ">")
}

func mustGet(n *Node, name string) string {
	v, _ := n.Get(name)
	return v
}

// figure renders an svg element. A decorative svg (a connector line or a
// small mark with no text) is dropped.
func (r *renderer) figure(n *Node) string {
	if decorative(n) {
		return ""
	}
	svg := SVG(n)
	if r.opt.Figure != nil {
		return r.opt.Figure(svg)
	}
	return svg
}

// decorative reports whether an svg is a small ornament: it has no text and
// one side of its view box is at most 24 units.
func decorative(n *Node) bool {
	if contains(n, "text", "foreignObject") {
		return false
	}
	vb, _ := n.Get("viewBox")
	f := strings.Fields(strings.ReplaceAll(vb, ",", " "))
	if len(f) != 4 {
		return false
	}
	w, err1 := strconv.ParseFloat(f[2], 64)
	h, err2 := strconv.ParseFloat(f[3], 64)
	if err1 != nil || err2 != nil {
		return false
	}
	return w <= 24 || h <= 24
}

// openFence returns the fence marker (three or more backticks or tildes) at
// the start of t, or "".
func openFence(t string) string {
	if t == "" || (t[0] != '`' && t[0] != '~') {
		return ""
	}
	n := 0
	for n < len(t) && t[n] == t[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return t[:n]
}

// closesFence reports whether line closes a code block opened by fence: a
// run of the same character at least as long, with only spaces after it.
func closesFence(line, fence string) bool {
	t := strings.TrimSpace(line)
	f := openFence(t)
	return f != "" && f[0] == fence[0] && len(f) >= len(fence) && strings.TrimSpace(t[len(f):]) == ""
}
