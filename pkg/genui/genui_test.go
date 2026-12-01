package genui

import (
	"errors"
	"strings"
	"testing"
)

func convert(t *testing.T, md string, opt Options) string {
	t.Helper()
	if opt.OnError == nil {
		opt.OnError = func(err error) { t.Errorf("widget error: %v", err) }
	}
	return Convert(md, opt)
}

func TestEachAndInterpolation(t *testing.T) {
	md := `Intro.

{@body const items = [{n: "a", v: 1}, {n: "b", v: 2.5}];}
<grid>
  {#each items as it, i}
  <grid-item><title>{i + 1}. {it.n}</title><caption>{it.v.toFixed(1)}</caption></grid-item>
  {/each}
</grid>

After.
`
	got := convert(t, md, Options{})
	for _, want := range []string{"- **1. a** *1.0*", "- **2. b** *2.5*", "Intro.", "After."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "<grid") || strings.Contains(got, "@body") {
		t.Errorf("markup left in\n%s", got)
	}
}

func TestIfElse(t *testing.T) {
	md := "{@body const [n, setN] = DIL.useState(3);}\n<card>{#if n > 5}<text>big</text>{:else if n > 2}<text>mid</text>{:else}<text>small</text>{/if}</card>\n"
	got := convert(t, md, Options{})
	if strings.TrimSpace(got) != "mid" {
		t.Fatalf("got %q", got)
	}
}

func TestEscapedBraceIsText(t *testing.T) {
	got := convert(t, "<card><math value=\"\\{1\\}\"/><text>set \\{1\\}</text></card>\n", Options{})
	if !strings.Contains(got, `$\{1\}$`) || !strings.Contains(got, `set \{1\}`) {
		t.Fatalf("got %q", got)
	}
}

func TestTable(t *testing.T) {
	md := `<table>
<table-row><table-cell>Name</table-cell><table-cell>Value</table-cell></table-row>
{#each [["x", 1], ["y|z", 2]] as r}<table-row><table-cell>{r[0]}</table-cell><table-cell>{r[1]}</table-cell></table-row>{/each}
</table>
`
	got := convert(t, md, Options{})
	for _, want := range []string{"| Name | Value |", "| --- | --- |", "| x | 1 |", `y\|z`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestSVGFigure(t *testing.T) {
	md := `<svg viewBox="0 0 100 50" width="100%"><text x={10} y="20" fontSize="12" onClick={() => 1}>hi</text><line x1="0" x2="100" strokeWidth={2}/></svg>
`
	var saved string
	got := convert(t, md, Options{Figure: func(svg string) string { saved = svg; return "![Figure](f.svg)" }})
	if strings.TrimSpace(got) != "![Figure](f.svg)" {
		t.Fatalf("got %q", got)
	}
	for _, want := range []string{`xmlns="http://www.w3.org/2000/svg"`, `width="100" height="50"`, `font-size="12"`, `stroke-width="2"`, `>hi</text>`} {
		if !strings.Contains(saved, want) {
			t.Errorf("missing %q in %s", want, saved)
		}
	}
	if strings.Contains(saved, "onClick") || strings.Contains(saved, "100%") {
		t.Errorf("bad svg %s", saved)
	}
}

func TestDecorativeSVGDropped(t *testing.T) {
	called := false
	got := convert(t, "<card><text>A</text><svg viewBox=\"0 0 4 16\"><line x1=\"2\" x2=\"2\" y1=\"0\" y2=\"16\"/></svg><text>B</text></card>\n",
		Options{Figure: func(string) string { called = true; return "fig" }})
	if called || strings.Contains(got, "fig") {
		t.Fatalf("decorative svg kept: %q", got)
	}
}

func TestCite(t *testing.T) {
	md := `Claim <Cite refs={["turn1view0","turn1view9"]}/> done.` + "\n"
	got := convert(t, md, Options{Cite: func(id string) (string, string) {
		if id == "turn1view0" {
			return "Docs", "https://example.com"
		}
		return "", ""
	}})
	if strings.TrimSpace(got) != "Claim ([Docs](https://example.com)) done." {
		t.Fatalf("got %q", got)
	}
}

func TestBadWidgetKeptAsSource(t *testing.T) {
	var errs []error
	md := "<card><text>{nope.x}</text></card>\n"
	got := Convert(md, Options{OnError: func(err error) { errs = append(errs, err) }})
	if len(errs) != 1 || !strings.Contains(got, "```svelte") || !strings.Contains(got, "{nope.x}") {
		t.Fatalf("errs %v got %q", errs, got)
	}
	var e error = errs[0]
	if errors.Unwrap(e) == nil && !strings.Contains(e.Error(), "nope") {
		t.Errorf("error does not name the expression: %v", e)
	}
}

func TestFencesUntouched(t *testing.T) {
	md := "```html\n<card><text>x</text></card>\n```\n"
	if got := convert(t, md, Options{}); got != md {
		t.Fatalf("got %q", got)
	}
}

func TestLongFence(t *testing.T) {
	md := "````md\n```python\n<card><text>x</text></card>\n```\n````\n<card><text>after</text></card>\n"
	got := convert(t, md, Options{})
	if !strings.Contains(got, "<card><text>x</text></card>") || !strings.HasSuffix(got, "after\n") {
		t.Fatalf("got %q", got)
	}
}
