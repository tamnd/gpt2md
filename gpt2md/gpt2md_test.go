package gpt2md

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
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

const testShareID = "6b0ed0dd-a44c-83ec-95a3-3eeef99ffd09"

const testPage = "<html><body>share page</body></html>"

// shareSite serves the share endpoint and the share page with the given
// status codes and bodies, and counts the requests to each path.
type shareSite struct {
	apiStatus, pageStatus int
	apiBody, pageBody     string

	mu     sync.Mutex
	hits   map[string]int
	accept map[string]string
}

func (s *shareSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.hits[r.URL.Path]++
	s.accept[r.URL.Path] = r.Header.Get("Accept")
	s.mu.Unlock()
	switch r.URL.Path {
	case "/backend-api/share/" + testShareID:
		w.WriteHeader(s.apiStatus)
		_, _ = w.Write([]byte(s.apiBody))
	case "/share/" + testShareID:
		w.WriteHeader(s.pageStatus)
		_, _ = w.Write([]byte(s.pageBody))
	default:
		http.NotFound(w, r)
	}
}

func (s *shareSite) hit(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func (s *shareSite) acceptOf(path string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.accept[path]
}

func newShareSite(t *testing.T, s *shareSite) *Client {
	t.Helper()
	s.hits = map[string]int{}
	s.accept = map[string]string{}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	c := NewClient()
	c.BaseURL = srv.URL
	c.Rate = 0
	c.Retries = 0
	return c
}

func readFixture(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/conv.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestShareAPIURL(t *testing.T) {
	want := "https://chatgpt.com/backend-api/share/" + testShareID
	if got := ShareAPIURL(testShareID); got != want {
		t.Fatalf("ShareAPIURL = %q, want %q", got, want)
	}
}

func TestLoadFromShareAPI(t *testing.T) {
	site := &shareSite{apiStatus: 200, apiBody: readFixture(t), pageStatus: 503}
	c := newShareSite(t, site)
	conv, err := Load(t.Context(), c, "https://chatgpt.com/share/"+testShareID+"?x=1")
	if err != nil {
		t.Fatal(err)
	}
	if conv.Title != "Small test" {
		t.Errorf("title %q", conv.Title)
	}
	if conv.Source != ShareURL(testShareID) {
		t.Errorf("source %q, want %q", conv.Source, ShareURL(testShareID))
	}
	if site.hit("/share/"+testShareID) != 0 {
		t.Error("fetched the page after the endpoint answered")
	}
	if got := site.acceptOf("/backend-api/share/" + testShareID); got != "application/json" {
		t.Errorf("endpoint Accept %q", got)
	}
}

func TestFetchShareFallsBackOn503(t *testing.T) {
	site := &shareSite{apiStatus: 503, apiBody: "busy", pageStatus: 200, pageBody: testPage}
	c := newShareSite(t, site)
	body, err := c.FetchShare(t.Context(), testShareID)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != testPage {
		t.Fatalf("body %q", body)
	}
	if site.hit("/backend-api/share/"+testShareID) != 1 || site.hit("/share/"+testShareID) != 1 {
		t.Errorf("endpoint hits %d, page hits %d", site.hit("/backend-api/share/"+testShareID), site.hit("/share/"+testShareID))
	}
}

func TestFetchShareFallsBackOnNonJSON(t *testing.T) {
	for _, apiBody := range []string{"<html>sign in</html>", `{"detail":"nope"}`, "{broken"} {
		site := &shareSite{apiStatus: 200, apiBody: apiBody, pageStatus: 200, pageBody: testPage}
		c := newShareSite(t, site)
		body, err := c.FetchShare(t.Context(), testShareID)
		if err != nil {
			t.Fatalf("%q: %v", apiBody, err)
		}
		if string(body) != testPage {
			t.Fatalf("%q: body %q", apiBody, body)
		}
	}
}

func TestFetchShareNotFound(t *testing.T) {
	site := &shareSite{apiStatus: 404, pageStatus: 404}
	c := newShareSite(t, site)
	_, err := c.FetchShare(t.Context(), testShareID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestFetchShareKeepsBothErrors(t *testing.T) {
	site := &shareSite{apiStatus: 404, pageStatus: 403}
	c := newShareSite(t, site)
	_, err := c.FetchShare(t.Context(), testShareID)
	if !errors.Is(err, ErrNotFound) || !errors.Is(err, ErrBlocked) {
		t.Fatalf("err = %v, want both ErrNotFound and ErrBlocked", err)
	}
}

func TestFetchShareVia(t *testing.T) {
	site := &shareSite{apiStatus: 503, pageStatus: 200, pageBody: testPage}
	c := newShareSite(t, site)
	c.Via = ViaAPI
	if _, err := c.FetchShare(t.Context(), testShareID); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("api only: err = %v", err)
	}
	if site.hit("/share/"+testShareID) != 0 {
		t.Error("api only fetched the page")
	}

	site = &shareSite{apiStatus: 200, apiBody: readFixture(t), pageStatus: 404}
	c = newShareSite(t, site)
	c.Via = ViaPage
	if _, err := c.FetchShare(t.Context(), testShareID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("page only: err = %v", err)
	}
	if site.hit("/backend-api/share/"+testShareID) != 0 {
		t.Error("page only asked the endpoint")
	}
	if got := site.acceptOf("/share/" + testShareID); !strings.HasPrefix(got, "text/html") {
		t.Errorf("page Accept %q", got)
	}

	c.Via = "bogus"
	if _, err := c.FetchShare(t.Context(), testShareID); err == nil {
		t.Fatal("unknown Via accepted")
	}
}
