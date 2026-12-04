// Package gpt2md reads a shared ChatGPT conversation and turns it into clean
// Markdown.
//
// The flow has three steps. Load (or FetchShare plus Parse) gets the
// conversation from a share URL, a saved page, or a JSON file. The parser
// keeps the messages on the shared branch with their text, images,
// attachments and references. Render writes the Markdown document.
package gpt2md

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// Version is the version string used in the User-Agent. The CLI sets it from
// the build metadata.
var Version = "dev"

// UserAgent returns the default User-Agent. The share pages answer plain
// tool User-Agents with an error, so the default has the form of a browser
// string and ends with a gpt2md token that names the tool and its home page.
func UserAgent() string {
	return "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 gpt2md/" +
		Version + " (+https://github.com/tamnd/gpt2md)"
}

// Host is the site that serves shared conversations.
const Host = "chatgpt.com"

// BaseURL is the root of every share URL.
const BaseURL = "https://" + Host

// Ways to fetch a share, for Client.Via.
const (
	// ViaAuto asks the JSON endpoint first and falls back to the share page.
	ViaAuto = "auto"
	// ViaAPI asks only the JSON endpoint at /backend-api/share/<id>.
	ViaAPI = "api"
	// ViaPage fetches only the HTML share page.
	ViaPage = "page"
)

// Errors that callers can test with errors.Is.
var (
	ErrNotFound    = errors.New("gpt2md: share not found")
	ErrBlocked     = errors.New("gpt2md: the site refused the request; save the page from a browser and pass the file")
	ErrUnavailable = errors.New("gpt2md: the site did not answer; try again later, or save the page from a browser and pass the file")
	ErrRateLimited = errors.New("gpt2md: rate limited")
	ErrBadRef      = errors.New("gpt2md: not a share URL, share id or file")
)

// Client fetches share pages over HTTP.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	// Rate is the minimum gap between requests. Zero means no pacing.
	Rate    time.Duration
	Retries int
	// Via picks how FetchShare gets a share: ViaAuto, ViaAPI or ViaPage.
	// Empty means ViaAuto.
	Via string
	// BaseURL is the site root that shares are fetched from. Empty means
	// the package BaseURL. Tests point it at a local server. The Source of
	// a loaded conversation is always the public share URL.
	BaseURL string

	last time.Time
}

// NewClient returns a Client with a 60s timeout, a 500ms gap between
// requests, and three retries on transient errors.
func NewClient() *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 60 * time.Second},
		UserAgent: UserAgent(),
		Rate:      500 * time.Millisecond,
		Retries:   3,
	}
}

// Get fetches rawURL and returns the body. It paces and retries on 429 and
// 5xx answers.
func (c *Client) Get(ctx context.Context, rawURL string) ([]byte, error) {
	return c.get(ctx, rawURL, acceptHTML)
}

const (
	acceptHTML = "text/html,application/xhtml+xml,*/*;q=0.8"
	acceptJSON = "application/json"
)

func (c *Client) get(ctx context.Context, rawURL, accept string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL, accept)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) do(ctx context.Context, rawURL, accept string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusNotFound:
		return nil, false, ErrNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, true, ErrRateLimited
	case resp.StatusCode == http.StatusForbidden:
		return nil, false, ErrBlocked
	case resp.StatusCode >= 500:
		return nil, true, fmt.Errorf("%w (http %d)", ErrUnavailable, resp.StatusCode)
	default:
		return nil, false, fmt.Errorf("gpt2md: http %d for %s", resp.StatusCode, rawURL)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.Rate <= 0 {
		return
	}
	if wait := c.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*time.Second, 5*time.Second)
}

var uuidRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ShareID returns the share id in ref. It accepts a bare id and the share
// URLs of chatgpt.com and chat.openai.com, with or without a query string.
func ShareID(ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if uuidRE.MatchString(ref) {
		return strings.ToLower(ref), nil
	}
	if !strings.Contains(ref, "://") && (strings.HasPrefix(ref, "chatgpt.com/") || strings.HasPrefix(ref, "chat.openai.com/")) {
		ref = "https://" + ref
	}
	u, err := url.Parse(ref)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", ErrBadRef
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, p := range parts {
		if p == "share" {
			for _, q := range parts[i+1:] {
				if uuidRE.MatchString(q) {
					return strings.ToLower(q), nil
				}
			}
		}
	}
	return "", ErrBadRef
}

// ShareURL returns the canonical URL of a share id.
func ShareURL(id string) string { return BaseURL + "/share/" + id }

// ShareAPIURL returns the URL of the JSON endpoint for a share id. It answers
// with the conversation object that the share page embeds.
func ShareAPIURL(id string) string { return BaseURL + "/backend-api/share/" + id }

func (c *Client) base() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return BaseURL
}

// FetchShare downloads the share for ref (an id or a URL). The body is the
// conversation JSON from the backend endpoint or the HTML share page;
// Parse reads both. With Via set to ViaAuto (or empty), it asks the JSON
// endpoint first and fetches the page when that fails or does not answer
// with a conversation. ErrNotFound means both said 404.
func (c *Client) FetchShare(ctx context.Context, ref string) ([]byte, error) {
	id, err := ShareID(ref)
	if err != nil {
		return nil, err
	}
	switch c.Via {
	case ViaAPI:
		return c.fetchAPI(ctx, id)
	case ViaPage:
		return c.fetchPage(ctx, id)
	case "", ViaAuto:
	default:
		return nil, fmt.Errorf("gpt2md: unknown fetch mode %q (want auto, api or page)", c.Via)
	}
	body, apiErr := c.fetchAPI(ctx, id)
	if apiErr == nil {
		return body, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	body, pageErr := c.fetchPage(ctx, id)
	if pageErr == nil {
		return body, nil
	}
	// When both fail the same way, the page error says it all.
	for _, kind := range []error{ErrNotFound, ErrBlocked, ErrUnavailable, ErrRateLimited} {
		if errors.Is(apiErr, kind) && errors.Is(pageErr, kind) {
			return nil, pageErr
		}
	}
	return nil, fmt.Errorf("share api: %w; share page: %w", apiErr, pageErr)
}

func (c *Client) fetchAPI(ctx context.Context, id string) ([]byte, error) {
	body, err := c.get(ctx, c.base()+"/backend-api/share/"+id, acceptJSON)
	if err != nil {
		return nil, err
	}
	if !isConversationJSON(body) {
		return nil, fmt.Errorf("%w: the share endpoint did not answer with a conversation", ErrNoConversation)
	}
	return body, nil
}

func (c *Client) fetchPage(ctx context.Context, id string) ([]byte, error) {
	return c.get(ctx, c.base()+"/share/"+id, acceptHTML)
}

// isConversationJSON reports whether body is a JSON object with a mapping or
// a linear_conversation, so an error object or an HTML page sent with a 200
// does not count as a share.
func isConversationJSON(body []byte) bool {
	t := bytes.TrimSpace(body)
	if len(t) == 0 || t[0] != '{' {
		return false
	}
	var probe struct {
		Mapping json.RawMessage `json:"mapping"`
		Linear  json.RawMessage `json:"linear_conversation"`
	}
	if err := json.Unmarshal(t, &probe); err != nil {
		return false
	}
	return hasValue(probe.Mapping) || hasValue(probe.Linear)
}

func hasValue(m json.RawMessage) bool {
	return len(m) > 0 && string(m) != "null"
}

// Load reads a conversation from ref. A URL or a bare share id is fetched
// with c.FetchShare, and Source is set to the share URL. "-" reads standard
// input. Anything else is a file path. Pages are parsed as HTML; data that
// starts with { or [ is parsed as JSON.
func Load(ctx context.Context, c *Client, ref string) (*Conversation, error) {
	data, source, err := read(ctx, c, ref)
	if err != nil {
		return nil, err
	}
	conv, err := Parse(data)
	if err != nil {
		return nil, err
	}
	// A file gives no reliable share URL: the conversation id in the page
	// can differ from the share id, so Source stays empty.
	if source != "" {
		conv.Source = source
	}
	return conv, nil
}

// LoadShare is Load for a share URL or share id only. It never reads a local
// file or standard input, so it is safe behind the serve and mcp commands,
// where the ref comes from a remote client.
func LoadShare(ctx context.Context, c *Client, ref string) (*Conversation, error) {
	id, err := ShareID(ref)
	if err != nil {
		return nil, fmt.Errorf("%w: %q; this command takes a share URL or id, use md or raw for a file", ErrBadRef, ref)
	}
	return Load(ctx, c, ShareURL(id))
}

// LoadRaw reads ref like Load and returns the conversation object as decoded
// from the page, with every field the site sends.
func LoadRaw(ctx context.Context, c *Client, ref string) (map[string]any, error) {
	data, _, err := read(ctx, c, ref)
	if err != nil {
		return nil, err
	}
	return ParseRaw(data)
}

func read(ctx context.Context, c *Client, ref string) (data []byte, source string, err error) {
	switch {
	case ref == "-":
		data, err = io.ReadAll(os.Stdin)
	case isFile(ref):
		data, err = os.ReadFile(ref)
	default:
		id, idErr := ShareID(ref)
		if idErr != nil {
			return nil, "", fmt.Errorf("%w: %q", ErrBadRef, ref)
		}
		source = ShareURL(id)
		data, err = c.FetchShare(ctx, id)
	}
	return data, source, err
}

func isFile(ref string) bool {
	st, err := os.Stat(ref)
	return err == nil && !st.IsDir()
}
