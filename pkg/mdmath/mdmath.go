// Package mdmath rewrites LaTeX math delimiters in Markdown.
//
// Language models and many LaTeX sources write inline math as \( ... \) and
// display math as \[ ... \]. Most Markdown renderers (GitHub, GitLab,
// Obsidian, pandoc, MkDocs, Hugo) expect $ ... $ and $$ ... $$ instead.
// ToDollars does that rewrite and leaves code untouched: fenced blocks,
// indented code inside fences, and inline code spans keep their text.
package mdmath

import (
	"strings"
)

// ToDollars rewrites \( x \) to $x$ and \[ x \] to a $$ display block.
//
// A display formula that starts on its own line becomes a block: an opening
// $$ line, the formula lines, and a closing $$ line, all at the indentation of
// the opening delimiter, so a formula inside a list item stays in the item.
// Blank lines inside a display formula are dropped, because both LaTeX and
// Markdown treat a blank line as the end of the block. A display formula in
// the middle of a line becomes $$x$$ on that line.
func ToDollars(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	var out strings.Builder
	out.Grow(len(src))
	lines := strings.SplitAfter(src, "\n")
	var prose strings.Builder
	flush := func() {
		if prose.Len() > 0 {
			out.WriteString(convertProse(prose.String()))
			prose.Reset()
		}
	}
	fence := ""
	for _, line := range lines {
		if fence != "" {
			out.WriteString(line)
			if closesFence(line, fence) {
				fence = ""
			}
			continue
		}
		if f := opensFence(line); f != "" {
			flush()
			fence = f
			out.WriteString(line)
			continue
		}
		prose.WriteString(line)
	}
	flush()
	return out.String()
}

// opensFence returns the fence marker (a run of ``` or ~~~) that line opens,
// or "" when line does not open a fence.
func opensFence(line string) string {
	t := strings.TrimLeft(line, " \t")
	for _, c := range []byte{'`', '~'} {
		n := 0
		for n < len(t) && t[n] == c {
			n++
		}
		if n >= 3 {
			if c == '`' && strings.Contains(strings.TrimRight(t[n:], "\n"), "`") {
				return "" // an inline code span, not a fence
			}
			return t[:n]
		}
	}
	return ""
}

func closesFence(line, fence string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, fence) {
		return false
	}
	return strings.Trim(t, fence[:1]) == ""
}

// convertProse rewrites the delimiters in a run of lines that holds no fences.
func convertProse(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '`':
			n := run(s, i, '`')
			if end := strings.Index(s[i+n:], s[i:i+n]); end >= 0 && run(s, i+n+end, '`') == n {
				stop := i + n + end + n
				b.WriteString(s[i:stop])
				i = stop
				continue
			}
			b.WriteString(s[i : i+n])
			i += n
		case c == '\\' && i+1 < len(s):
			switch s[i+1] {
			case '\\':
				b.WriteString(`\\`)
				i += 2
			case '(':
				if end := closing(s, i+2, ')'); end >= 0 {
					inner := strings.TrimSpace(s[i+2 : end])
					b.WriteString("$" + inner + "$")
					i = end + 2
					continue
				}
				b.WriteString(`\(`)
				i += 2
			case '[':
				if end := closing(s, i+2, ']'); end >= 0 {
					i = display(&b, s, i, end)
					continue
				}
				b.WriteString(`\[`)
				i += 2
			default:
				b.WriteByte(c)
				i++
			}
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// run counts the bytes equal to c starting at i.
func run(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

// closing finds the index of the backslash of the closing \) or \] at or
// after i. A pair of backslashes is an escaped backslash (a LaTeX line break),
// so \\) does not close. It returns -1 when there is no closing delimiter.
func closing(s string, i int, delim byte) int {
	for i+1 < len(s) {
		if s[i] == '\\' {
			if s[i+1] == delim {
				return i
			}
			i += 2
			continue
		}
		if delim == ')' && s[i] == '\n' && i+1 < len(s) && s[i+1] == '\n' {
			return -1 // inline math does not cross a paragraph break
		}
		i++
	}
	return -1
}

// display writes the display formula that opens at start and closes at end,
// and returns the index just after the closing delimiter.
func display(b *strings.Builder, s string, start, end int) int {
	lineStart := strings.LastIndexByte(s[:start], '\n') + 1
	prefix := s[lineStart:start]
	after := end + 2
	inner := s[start+2 : end]

	if strings.TrimSpace(prefix) != "" {
		b.WriteString("$$" + strings.TrimSpace(collapse(inner)) + "$$")
		return after
	}

	indent := prefix
	body := formulaLines(inner)
	b.WriteString("$$\n")
	for _, l := range body {
		b.WriteString(indent + l + "\n")
	}
	b.WriteString(indent + "$$")

	// Text after the closing delimiter on the same line goes to its own line.
	rest := after
	for rest < len(s) && (s[rest] == ' ' || s[rest] == '\t') {
		rest++
	}
	if rest < len(s) && s[rest] != '\n' {
		b.WriteString("\n" + indent)
		return rest
	}
	return after
}

// formulaLines splits a display formula into lines with blank lines removed
// and the common indentation stripped.
func formulaLines(inner string) []string {
	var lines []string
	for l := range strings.SplitSeq(inner, "\n") {
		l = strings.TrimRight(l, " \t")
		if strings.TrimSpace(l) == "" {
			continue
		}
		lines = append(lines, l)
	}
	common := -1
	for _, l := range lines {
		n := len(l) - len(strings.TrimLeft(l, " \t"))
		if common < 0 || n < common {
			common = n
		}
	}
	for k, l := range lines {
		if common > 0 {
			lines[k] = l[common:]
		}
	}
	return lines
}

// collapse joins the lines of an inline display formula with single spaces.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
