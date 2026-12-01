// Package genui turns the component markup that some chat answers embed in
// their Markdown into plain Markdown.
//
// The markup looks like Svelte: lowercase layout tags (card, grid, box, row,
// title, caption, text, table, svg and so on), {expr} interpolation,
// {#each list as item, i} ... {/each}, {#if cond} ... {:else} ... {/if}, and
// {@body statement} lines that set up state before a widget. Expressions are
// JavaScript, so the package evaluates them with goja, a JavaScript engine
// written in Go. Interactive state (useState) is shown at its initial value.
//
// Layout becomes Markdown text and lists, tables become Markdown tables,
// and svg elements become standalone SVG documents that the caller can save
// as files or inline.
package genui

import (
	"fmt"
	"strings"
)

// tmpl is a node of the parsed template.
type tmpl any

type elemT struct {
	name  string
	attrs []attrT
	kids  []tmpl
}

type attrT struct {
	name string
	val  string // literal value, or the expression when expr is true
	expr bool
	bare bool
}

type textT struct{ s string }

type interpT struct{ expr string }

type eachT struct {
	list string
	pats []string // item pattern, then optional index name
	kids []tmpl
	alt  []tmpl // {:else} branch for an empty list
}

type ifT struct {
	conds []string
	kids  [][]tmpl
	alt   []tmpl
}

type parser struct {
	s   string
	pos int
}

func (p *parser) errf(format string, a ...any) error {
	return fmt.Errorf("genui: at %d: %s", p.pos, fmt.Sprintf(format, a...))
}

// voidTags never have children or a closing tag.
var voidTags = map[string]bool{"br": true, "hr": true, "img": true}

// parseNodes reads nodes until a terminator: a closing tag, {/each}, {/if},
// {:else ...}, or the end of input. It returns the nodes and the terminator
// text ("" at the end of input).
func (p *parser) parseNodes() ([]tmpl, string, error) {
	var out []tmpl
	var text strings.Builder
	flushText := func() {
		if text.Len() > 0 {
			out = append(out, textT{text.String()})
			text.Reset()
		}
	}
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == '<' && strings.HasPrefix(p.s[p.pos:], "<!--"):
			end := strings.Index(p.s[p.pos:], "-->")
			if end < 0 {
				return nil, "", p.errf("unclosed comment")
			}
			p.pos += end + 3
		case c == '<' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '/':
			flushText()
			end := strings.IndexByte(p.s[p.pos:], '>')
			if end < 0 {
				return nil, "", p.errf("unclosed end tag")
			}
			term := p.s[p.pos : p.pos+end+1]
			p.pos += end + 1
			return out, term, nil
		case c == '<' && p.pos+1 < len(p.s) && isNameStart(p.s[p.pos+1]):
			flushText()
			e, err := p.parseElement()
			if err != nil {
				return nil, "", err
			}
			out = append(out, e)
		case c == '\\' && p.pos+1 < len(p.s) && (p.s[p.pos+1] == '{' || p.s[p.pos+1] == '}'):
			// An escaped brace is text (LaTeX such as \{1\}).
			text.WriteString(p.s[p.pos : p.pos+2])
			p.pos += 2
		case c == '{':
			flushText()
			expr, err := p.braced()
			if err != nil {
				return nil, "", err
			}
			t := strings.TrimSpace(expr)
			switch {
			case strings.HasPrefix(t, "#each "):
				n, err := p.parseEach(strings.TrimSpace(t[len("#each "):]))
				if err != nil {
					return nil, "", err
				}
				out = append(out, n)
			case strings.HasPrefix(t, "#if "):
				n, err := p.parseIf(strings.TrimSpace(t[len("#if "):]))
				if err != nil {
					return nil, "", err
				}
				out = append(out, n)
			case strings.HasPrefix(t, "/"), strings.HasPrefix(t, ":"):
				return out, "{" + t + "}", nil
			case strings.HasPrefix(t, "@"):
				// {@const ...} or {@html ...} inside a widget: not supported,
				// and dropped.
			default:
				out = append(out, interpT{t})
			}
		default:
			text.WriteByte(c)
			p.pos++
		}
	}
	flushText()
	return out, "", nil
}

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isNameByte(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' || c == '.'
}

func (p *parser) parseElement() (elemT, error) {
	p.pos++ // <
	start := p.pos
	for p.pos < len(p.s) && isNameByte(p.s[p.pos]) {
		p.pos++
	}
	e := elemT{name: p.s[start:p.pos]}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) {
			return e, p.errf("unclosed tag <%s", e.name)
		}
		if strings.HasPrefix(p.s[p.pos:], "/>") {
			p.pos += 2
			return e, nil
		}
		if p.s[p.pos] == '>' {
			p.pos++
			break
		}
		if p.s[p.pos] == '{' {
			// {...spread} or {shorthand}
			expr, err := p.braced()
			if err != nil {
				return e, err
			}
			t := strings.TrimSpace(expr)
			if !strings.HasPrefix(t, "...") {
				e.attrs = append(e.attrs, attrT{name: t, val: t, expr: true})
			}
			continue
		}
		ns := p.pos
		for p.pos < len(p.s) && !strings.ContainsRune(" \t\r\n=/>", rune(p.s[p.pos])) {
			p.pos++
		}
		name := p.s[ns:p.pos]
		if name == "" {
			return e, p.errf("bad attribute in <%s", e.name)
		}
		p.skipSpace()
		if p.pos >= len(p.s) || p.s[p.pos] != '=' {
			e.attrs = append(e.attrs, attrT{name: name, bare: true})
			continue
		}
		p.pos++ // =
		p.skipSpace()
		if p.pos >= len(p.s) {
			return e, p.errf("missing attribute value")
		}
		switch q := p.s[p.pos]; q {
		case '"', '\'':
			end := strings.IndexByte(p.s[p.pos+1:], q)
			if end < 0 {
				return e, p.errf("unclosed attribute value")
			}
			e.attrs = append(e.attrs, attrT{name: name, val: p.s[p.pos+1 : p.pos+1+end]})
			p.pos += end + 2
		case '{':
			expr, err := p.braced()
			if err != nil {
				return e, err
			}
			e.attrs = append(e.attrs, attrT{name: name, val: expr, expr: true})
		default:
			vs := p.pos
			for p.pos < len(p.s) && !strings.ContainsRune(" \t\r\n/>", rune(p.s[p.pos])) {
				p.pos++
			}
			e.attrs = append(e.attrs, attrT{name: name, val: p.s[vs:p.pos]})
		}
	}
	if voidTags[e.name] {
		return e, nil
	}
	kids, term, err := p.parseNodes()
	if err != nil {
		return e, err
	}
	if term != "</"+e.name+">" {
		return e, p.errf("<%s> closed by %q", e.name, term)
	}
	e.kids = kids
	return e, nil
}

func (p *parser) parseEach(head string) (eachT, error) {
	n := eachT{}
	i := lastTopLevel(head, " as ")
	if i < 0 {
		return n, p.errf("each without as: %q", head)
	}
	n.list = strings.TrimSpace(head[:i])
	pat := strings.TrimSpace(head[i+4:])
	// Drop a key expression: {#each items as item (item.id)}.
	if strings.HasSuffix(pat, ")") {
		if k := lastTopLevel(pat, "("); k > 0 {
			pat = strings.TrimSpace(pat[:k])
		}
	}
	if c := lastTopLevel(pat, ","); c >= 0 {
		n.pats = []string{strings.TrimSpace(pat[:c]), strings.TrimSpace(pat[c+1:])}
	} else {
		n.pats = []string{pat}
	}
	kids, term, err := p.parseNodes()
	if err != nil {
		return n, err
	}
	n.kids = kids
	if term == "{:else}" {
		alt, t2, err := p.parseNodes()
		if err != nil {
			return n, err
		}
		n.alt, term = alt, t2
	}
	if term != "{/each}" {
		return n, p.errf("each closed by %q", term)
	}
	return n, nil
}

func (p *parser) parseIf(cond string) (ifT, error) {
	n := ifT{}
	for {
		kids, term, err := p.parseNodes()
		if err != nil {
			return n, err
		}
		n.conds = append(n.conds, cond)
		n.kids = append(n.kids, kids)
		switch {
		case term == "{/if}":
			return n, nil
		case term == "{:else}":
			alt, t2, err := p.parseNodes()
			if err != nil {
				return n, err
			}
			if t2 != "{/if}" {
				return n, p.errf("if closed by %q", t2)
			}
			n.alt = alt
			return n, nil
		case strings.HasPrefix(term, "{:else if "):
			cond = strings.TrimSuffix(strings.TrimPrefix(term, "{:else if "), "}")
		default:
			return n, p.errf("if closed by %q", term)
		}
	}
}

func (p *parser) skipSpace() {
	for p.pos < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.pos])) {
		p.pos++
	}
}

// braced reads a {...} group that starts at p.pos and returns its content.
// It tracks nested brackets and JavaScript string literals.
func (p *parser) braced() (string, error) {
	end, err := matchBrace(p.s, p.pos)
	if err != nil {
		return "", p.errf("%v", err)
	}
	inner := p.s[p.pos+1 : end]
	p.pos = end + 1
	return inner, nil
}

// matchBrace returns the index of the brace that closes the one at start.
func matchBrace(s string, start int) (int, error) {
	depth := 0
	for i := start; i < len(s); i++ {
		switch c := s[i]; c {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth--
			if depth == 0 {
				if c != '}' {
					return 0, fmt.Errorf("mismatched %q", c)
				}
				return i, nil
			}
		case '"', '\'', '`':
			j := i + 1
			for j < len(s) && s[j] != c {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(s) {
				return 0, fmt.Errorf("unclosed string")
			}
			i = j
		}
	}
	return 0, fmt.Errorf("unclosed brace")
}

// lastTopLevel returns the last index of sep in s that is outside brackets
// and strings, or -1.
func lastTopLevel(s, sep string) int {
	depth := 0
	last := -1
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '{', '[', '(':
			if depth == 0 && sep == "(" && c == '(' {
				last = i
			}
			depth++
		case '}', ']', ')':
			depth--
		case '"', '\'', '`':
			j := i + 1
			for j < len(s) && s[j] != c {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			i = j
			continue
		}
		if depth == 0 && sep != "(" && strings.HasPrefix(s[i:], sep) {
			last = i
		}
	}
	return last
}
