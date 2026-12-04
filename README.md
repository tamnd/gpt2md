# gpt2md

gpt2md converts a public shared chat conversation into one Markdown document.

You give it a share URL such as `https://chatgpt.com/share/<id>`, a bare share id, a share page that you saved from a browser, a JSON export, or standard input. It writes a Markdown file with YAML front matter, one heading per turn, formulas in `$` and `$$` form, clean links, and the tables and charts of the answers. It does not need an account or an API key.

gpt2md is one Go binary with no cgo. The same code is also a Go library and a resource-URI driver.

## Install

With Go:

```bash
go install github.com/tamnd/gpt2md/cmd/gpt2md@latest
```

Prebuilt archives for Linux, macOS, Windows and FreeBSD, and deb, rpm and apk packages, are on the [releases](https://github.com/tamnd/gpt2md/releases) page.

The container image is on GitHub Container Registry:

```bash
docker run --rm ghcr.io/tamnd/gpt2md:latest md https://chatgpt.com/share/<id>
```

## Usage

```bash
gpt2md md https://chatgpt.com/share/<id>              # Markdown to standard output
gpt2md md https://chatgpt.com/share/<id> -O chat.md   # Markdown to a file
gpt2md md <id> -O chat.md --images images             # save charts and images next to the file
gpt2md md saved-page.html -O chat.md                  # a share page saved from a browser
gpt2md md conversation.json                           # a JSON export
curl -s https://example.com/chat.json | gpt2md md -   # standard input
gpt2md md <id> --all                                  # also show tool calls and reasoning
gpt2md md <id> --toc --no-front-matter                # a table of contents and no YAML block
```

Flags of `md`:

| Flag | Meaning |
|---|---|
| `-O, --out FILE` | Write to FILE instead of standard output. |
| `--all` | Also write tool calls, tool output and reasoning in collapsed blocks. |
| `--keep-math` | Keep the `\( \)` and `\[ \]` math delimiters. |
| `--no-front-matter` | Do not write the YAML front matter. |
| `--no-shift-headings` | Do not nest the headings of a message under its role heading. |
| `--heading-level N` | Level of the role headings. The default is 2. |
| `--number` | Number the turns. |
| `--toc` | Write a table of contents. This sets `--number`. |
| `--user-label TEXT` | Heading text for user turns. The default is `User`. |
| `--assistant-label TEXT` | Heading text for assistant turns. The default is `Assistant`. |
| `--images DIR` | Save the charts as SVG files in DIR, download remote images into DIR, and link them locally. |
| `--user-agent UA` | Send this User-Agent. |
| `--via auto\|api\|page` | How to fetch a share. `auto` (the default) asks the JSON endpoint and falls back to the share page, `api` asks only the endpoint, `page` fetches only the page. |

Other commands:

```bash
gpt2md raw <ref>                       # the decoded conversation JSON, with every field (also takes --via)
gpt2md get <ref> -o json               # the conversation as one record
gpt2md messages <ref> -o table         # one record per message
gpt2md messages <ref> --all -o jsonl   # include tool calls, tool output and hidden messages
gpt2md serve --addr :7777              # the get and messages operations over HTTP
gpt2md mcp                             # the same operations as MCP tools over stdio
gpt2md version
```

The `get` and `messages` commands share one output contract: `-o table|markdown|json|jsonl|csv|tsv|url|raw`, `--fields` to pick columns, `--template` for a custom line, and `-n` to limit the count. The default format is a table on a terminal and JSONL in a pipe. The `get` record has a `markdown` field with the document in the default form, so `gpt2md get <ref> --template '{{.markdown}}'` prints it.

## Sample output

```markdown
---
title: "Small test"
source: https://chatgpt.com/share/11111111-2222-3333-4444-555555555555
conversation_id: 11111111-2222-3333-4444-555555555555
model: test-model
created: 2025-12-01T11:53:20Z
updated: 2025-12-01T11:55:00Z
turns: 2
---

# Small test

## User

What is $x^2$ at 3?

## Assistant

### Answer

It is 9:
$$
x^2 = 9
$$
See [docs](https://example.com/a?x=1).
```

In the source, the formula was `\(x^2\)`, the display block was `\[ ... \]`, the answer heading was `# Answer`, and the link had a `utm_source` parameter.

## Conversion rules

- **Front matter.** The YAML block has `title`, `source`, `conversation_id`, `model`, `created`, `updated` and `turns`. Empty fields are left out. The dates are RFC 3339 in UTC. `turns` is the number of role headings.
- **Messages.** The document shows the messages that the share page shows: the user messages and the final answers. Consecutive messages from one side go under one heading. `--all` adds tool calls, tool output, reasoning summaries and status lines in `<details>` blocks. Tool output is cut at 20000 bytes.
- **Headings.** Each turn gets a `## User` or `## Assistant` heading. The headings inside a message move down so that they nest below the role heading. The deepest level is 6.
- **Math.** `\( x \)` becomes `$x$`. `\[ x \]` becomes a `$$` block, and the block keeps the indent of a list item. Code blocks and code spans do not change.
- **Citations.** Citation markers become Markdown links to the sources. Markers with no source are removed. `<Cite>` tags get their links from the citation data in the message metadata.
- **Links.** gpt2md removes `utm_*` tracking parameters from every URL.
- **Widgets.** Some answers hold component markup, such as `card`, `grid`, `table` and `svg` elements with JavaScript template expressions. gpt2md evaluates the expressions with goja and writes the result as text, lists and Markdown tables. An `svg` chart becomes a `figure-<hash>.svg` file when you set `--images`. Otherwise the SVG is inline. Small decorative SVG marks are dropped. Interactive controls show their initial state, and a short note follows the widget.
- **Failed widgets.** When a widget does not evaluate, gpt2md keeps its source in a fenced `svelte` block and writes a warning to standard error.
- **Images.** Images with a public URL become Markdown images. The files of uploaded user images are not public, so gpt2md writes a placeholder line such as `> Image: file_abc123 (800x600)`. Attachments become a line with the name, type and size.
- **Text.** Line endings become `\n`. Trailing spaces are removed, but a two-space hard break stays. Runs of blank lines become one blank line.

The [conversion reference](https://gpt2md.tamnd.com/reference/conversion/) gives the full rules.

## Network behavior

For a share URL or id, gpt2md first asks the JSON endpoint `https://chatgpt.com/backend-api/share/<id>` with `Accept: application/json`. When that request fails, or the answer is not a conversation, it fetches the HTML share page `https://chatgpt.com/share/<id>` instead. The share page often answers 503 now, so the endpoint is the path that usually works. `--via api` or `--via page` on `md` and `raw` uses one path only. Either way the `source` field is the share URL. The share pages reject plain tool User-Agents, so the default User-Agent has the form of a browser string and ends with a `gpt2md/<version> (+https://github.com/tamnd/gpt2md)` token. The client waits at least 1 s between requests. It retries network errors, 429 answers and 5xx answers up to three times with a backoff. When the site answers 403, gpt2md stops and tells you to save the page from a browser and pass the file. The global flags `--rate`, `--retries` and `--timeout` change these settings for every command. The `get` and `messages` commands read share URLs and ids only, so `serve` and `mcp` never read local files.

## Library use

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/tamnd/gpt2md/gpt2md"
)

func main() {
	ctx := context.Background()
	client := gpt2md.NewClient()

	// Load accepts a share URL, a share id, a file path, or "-".
	conv, err := gpt2md.Load(ctx, client, "https://chatgpt.com/share/<id>")
	if err != nil {
		log.Fatal(err)
	}

	opt := gpt2md.DefaultRenderOptions()
	opt.TOC = true
	opt.Figure = gpt2md.SaveFigures("images", "images", nil)
	opt.OnWidgetError = func(err error) { log.Printf("widget: %v", err) }

	doc := gpt2md.Render(conv, opt)
	doc, err = gpt2md.LocalizeImages(ctx, client, doc, "images", "images")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("chat.md", []byte(doc), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`gpt2md.Parse` reads page HTML or JSON bytes that you already have. `Conversation.Messages` holds every message of the shared branch, and `Message.Visible` marks the messages of the default view. The packages under `pkg/` work alone:

- `pkg/turbostream` decodes the turbo-stream data in a share page. Use `turbostream.DecodeHTML` on a page or `turbostream.Decode` on a payload.
- `pkg/mdmath` changes `\( \)` and `\[ \]` math to `$` and `$$` with `mdmath.ToDollars`. It does not change code.
- `pkg/genui` converts component markup in Markdown to plain Markdown with `genui.Convert`.

## Use it as a resource-URI driver

The `gpt2md` package registers a `gpt2md` domain, in the same way that a database driver registers with `database/sql`. A host program enables it with one blank import:

```go
import _ "github.com/tamnd/gpt2md/gpt2md"
```

The domain has one resource type, `share`, keyed by the share id. It matches links on `chatgpt.com` and `chat.openai.com`. A host such as [ant](https://github.com/tamnd/ant) can then address shared conversations as URIs:

```bash
ant get gpt2md://share/<id>                       # the conversation record
ant cat gpt2md://share/<id>                       # the Markdown document
ant ls  gpt2md://share/<id>                       # the messages
ant url gpt2md://share/<id>                       # https://chatgpt.com/share/<id>
ant resolve https://chatgpt.com/share/<id>        # the link, as gpt2md://share/<id>
```

## Package layout

```
cmd/gpt2md/        main package: passes cli.NewApp to kit.Run
cli/               the command tree: md, raw, version, and the kit operations
gpt2md/            the library: HTTP client, parser, renderer, images, and domain.go (the driver)
pkg/turbostream/   turbo-stream decoder for React Router and Remix pages
pkg/mdmath/        LaTeX math delimiter rewrite for Markdown
pkg/genui/         component markup to Markdown, with goja for the expressions
docs/              tago documentation site
```

The repository has no `internal/` directory. The parsers that other tools can use are in `pkg/`.

## Development

```bash
make build      # ./bin/gpt2md with version data
make test       # go test ./...
make vet        # go vet ./...
make fmt        # gofmt -w -s .
make run ARGS='md <id>'
```

You can also run `go test ./...` directly. The tests use fixtures in `gpt2md/testdata` and need no network.

## Releasing

Push a version tag. GitHub Actions runs GoReleaser, which builds the archives, the Linux packages, the multi-arch image on GHCR, checksums, SBOMs and a cosign signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps skip themselves until their tokens exist.

## License

Apache-2.0. See [LICENSE](LICENSE).
