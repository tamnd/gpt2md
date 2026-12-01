package gpt2md

import (
	"os"
	"strings"
	"testing"
)

func load(t *testing.T) *Conversation {
	t.Helper()
	data, err := os.ReadFile("testdata/conv.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseJSON(t *testing.T) {
	c := load(t)
	if c.Title != "Small test" || c.ID != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("title %q id %q", c.Title, c.ID)
	}
	if len(c.Messages) != 4 {
		t.Fatalf("got %d messages, want 4", len(c.Messages))
	}
	var visible []string
	for _, m := range c.Messages {
		if m.Visible {
			visible = append(visible, m.ID)
		}
	}
	if strings.Join(visible, ",") != "u1,a2" {
		t.Fatalf("visible %v", visible)
	}
}

func TestRender(t *testing.T) {
	c := load(t)
	doc := Render(c, DefaultRenderOptions())
	for _, want := range []string{
		"title: \"Small test\"",
		"turns: 2",
		"# Small test",
		"## User",
		"What is $x^2$ at 3?",
		"## Assistant",
		"### Answer",
		"$$\nx^2 = 9\n$$",
		"(https://example.com/a?x=1)",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q in\n%s", want, doc)
		}
	}
	for _, bad := range []string{"Thinking about it", "print(3**2)", "utm_source"} {
		if strings.Contains(doc, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
}

func TestRenderAll(t *testing.T) {
	c := load(t)
	o := DefaultRenderOptions()
	o.All = true
	o.FrontMatter = false
	doc := Render(c, o)
	if !strings.Contains(doc, "<details>") || !strings.Contains(doc, "print(3**2)") {
		t.Fatalf("tool call not shown:\n%s", doc)
	}
	if strings.HasPrefix(doc, "---") {
		t.Fatal("front matter written")
	}
}

func TestShareID(t *testing.T) {
	const id = "6b0ed0dd-a44c-83ec-95a3-3eeef99ffd09"
	for _, in := range []string{
		id,
		"https://chatgpt.com/share/" + id,
		"https://chatgpt.com/share/" + id + "?ogimg=plain",
		"chatgpt.com/share/" + id,
	} {
		got, err := ShareID(in)
		if err != nil || got != id {
			t.Errorf("ShareID(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ShareID("hello"); err == nil {
		t.Error("ShareID accepted a bad ref")
	}
}

func TestStripTracking(t *testing.T) {
	cases := map[string]string{
		"https://a.org/x?utm_source=chat":  "https://a.org/x",
		"https://a.org/x?q=1&utm_medium=m": "https://a.org/x?q=1",
		"https://a.org/x?q=1":              "https://a.org/x?q=1",
	}
	for in, want := range cases {
		if got := StripTracking(in); got != want {
			t.Errorf("StripTracking(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanTextReferences(t *testing.T) {
	marker := "\ue200cite\ue202turn0search0\ue201"
	text := "Fact" + marker + " here."
	n := len([]rune("Fact"))
	refs := []Reference{{Matched: marker, Start: n, End: n + len([]rune(marker)), Type: "hidden"}}
	got := CleanText(text, refs)
	if got != "Fact here." {
		t.Fatalf("CleanText = %q", got)
	}
	// Without a reference the marker regex still removes it.
	if got := CleanText(text, nil); got != "Fact here." {
		t.Fatalf("CleanText without refs = %q", got)
	}
}

func TestIsSVG(t *testing.T) {
	if !isSVG([]byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`)) || isSVG([]byte("hello")) {
		t.Fatal("isSVG")
	}
}

func TestLoadShareRejectsFiles(t *testing.T) {
	if _, err := LoadShare(t.Context(), NewClient(), "testdata/conv.json"); err == nil {
		t.Fatal("LoadShare read a file")
	}
}
