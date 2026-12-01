package gpt2md

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var mdImageRE = regexp.MustCompile(`!\[([^\]]*)\]\((https?://[^)\s]+)\)`)

// LocalizeImages downloads every remote image in a Markdown document into
// dir and rewrites the links to rel/<file>. A file is named by the SHA-256 of
// its URL, so running the command again reuses the files. An image that fails
// to download keeps its remote link.
func LocalizeImages(ctx context.Context, c *Client, doc, dir, rel string) (string, error) {
	matches := mdImageRE.FindAllStringSubmatch(doc, -1)
	if len(matches) == 0 {
		return doc, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return doc, err
	}
	local := map[string]string{}
	for _, m := range matches {
		u := m[2]
		if _, done := local[u]; done {
			continue
		}
		name, err := fetchImage(ctx, c, u, dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gpt2md: image %s: %v\n", u, err)
			continue
		}
		local[u] = path.Join(rel, name)
	}
	return mdImageRE.ReplaceAllStringFunc(doc, func(s string) string {
		m := mdImageRE.FindStringSubmatch(s)
		if p, ok := local[m[2]]; ok {
			return "![" + m[1] + "](" + p + ")"
		}
		return s
	}), nil
}

func fetchImage(ctx context.Context, c *Client, u, dir string) (string, error) {
	sum := sha256.Sum256([]byte(u))
	base := hex.EncodeToString(sum[:8])
	if existing, _ := filepath.Glob(filepath.Join(dir, base+".*")); len(existing) > 0 {
		return filepath.Base(existing[0]), nil
	}
	body, err := c.Get(ctx, u)
	if err != nil {
		return "", err
	}
	ct := http.DetectContentType(body)
	if isSVG(body) {
		ct = "image/svg+xml"
	}
	if !strings.HasPrefix(ct, "image/") {
		return "", fmt.Errorf("not an image (%s)", ct)
	}
	name := base + extFor(ct, u)
	return name, os.WriteFile(filepath.Join(dir, name), body, 0o644)
}

func extFor(ct, u string) string {
	switch {
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "jpeg"):
		return ".jpg"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "svg"), strings.HasSuffix(strings.ToLower(u), ".svg"):
		return ".svg"
	}
	if e := path.Ext(strings.SplitN(u, "?", 2)[0]); len(e) > 1 && len(e) <= 5 {
		return e
	}
	return ".img"
}

// SaveFigures returns a RenderOptions.Figure function that writes each SVG
// to dir, named by the SHA-256 of its content, and links it as rel/<file>.
// When a file cannot be written the SVG is inlined and onErr is called.
func SaveFigures(dir, rel string, onErr func(error)) func(svg string) string {
	n := 0
	return func(svg string) string {
		n++
		sum := sha256.Sum256([]byte(svg))
		name := "figure-" + hex.EncodeToString(sum[:6]) + ".svg"
		if err := os.MkdirAll(dir, 0o755); err != nil {
			if onErr != nil {
				onErr(err)
			}
			return svg
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(svg+"\n"), 0o644); err != nil {
			if onErr != nil {
				onErr(err)
			}
			return svg
		}
		return fmt.Sprintf("![Figure %d](%s)", n, path.Join(rel, name))
	}
}

// isSVG reports whether body looks like an SVG document. The standard
// content sniffer never reports SVG, so the check looks for the root tag.
func isSVG(body []byte) bool {
	head := body
	if len(head) > 1024 {
		head = head[:1024]
	}
	return strings.Contains(strings.ToLower(string(head)), "<svg")
}
