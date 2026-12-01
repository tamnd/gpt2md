package mdmath

import "testing"

func TestToDollars(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"inline", `Let \( x^2 \) be given.`, `Let $x^2$ be given.`},
		{"inline twice", `\(a\) and \(b\)`, `$a$ and $b$`},
		{"display block", "Then\n\n\\[\nx = y\n\\]\n\nso", "Then\n\n$$\nx = y\n$$\n\nso"},
		{"display one line", "\\[ x = y \\]\n", "$$\nx = y\n$$\n"},
		{"display mid line", `we get \[ x = y \] here`, `we get $$x = y$$ here`},
		{"display in list", "- item\n\n  \\[\n  a \\le b\n  \\]\n", "- item\n\n  $$\n  a \\le b\n  $$\n"},
		{"display drops blank lines", "\\[\na\n\nb\n\\]", "$$\na\nb\n$$"},
		{"display then text", "\\[ a \\] then", "$$\na\n$$\nthen"},
		{"line break in matrix", `\[ \begin{pmatrix} 1 \\ (2) \end{pmatrix} \]`, "$$\n\\begin{pmatrix} 1 \\\\ (2) \\end{pmatrix}\n$$"},
		{"escaped backslash", `a \\(b) c`, `a \\(b) c`},
		{"code span", "use `\\(x\\)` here", "use `\\(x\\)` here"},
		{"double code span", "``a \\(x\\) ` b`` and \\(y\\)", "``a \\(x\\) ` b`` and $y$"},
		{"fence", "```tex\n\\(x\\)\n```\n\\(y\\)", "```tex\n\\(x\\)\n```\n$y$"},
		{"tilde fence", "~~~\n\\[x\\]\n~~~\n", "~~~\n\\[x\\]\n~~~\n"},
		{"unclosed", `a \( b`, `a \( b`},
		{"inline stops at paragraph", "a \\( b\n\nc \\) d", "a \\( b\n\nc \\) d"},
		{"dollar prose", `costs $5`, `costs $5`},
		{"crlf", "\\(a\\)\r\nb", "$a$\nb"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ToDollars(c.in); got != c.want {
				t.Errorf("ToDollars(%q)\n got %q\nwant %q", c.in, got, c.want)
			}
		})
	}
}
