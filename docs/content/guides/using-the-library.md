---
title: "Using the library"
description: "Load, parse and render shared conversations in a Go program."
weight: 20
---

The `gpt2md` command is a thin layer over the Go package `github.com/tamnd/gpt2md/gpt2md`. You can use the package to convert conversations in your own program.

```bash
go get github.com/tamnd/gpt2md
```

## Convert a share link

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

## The steps

- `gpt2md.NewClient` returns a client with a 60 s timeout, a 500 ms gap between requests, three retries and the default User-Agent. You can change the `HTTP`, `UserAgent`, `Rate` and `Retries` fields. `Via` picks how a share is fetched: `gpt2md.ViaAuto` (the default), `gpt2md.ViaAPI` or `gpt2md.ViaPage`. `BaseURL` points the client at another site root, which is useful in tests.
- `gpt2md.Load` reads the input, fetches the share when the input is a URL or an id, and parses it. It sets `Conversation.Source` to the share URL. The fetch goes through `Client.FetchShare`, which asks the JSON endpoint (`gpt2md.ShareAPIURL(id)`) first and falls back to the share page (`gpt2md.ShareURL(id)`).
- `gpt2md.Render` writes the Markdown document. It does not use the network.
- `gpt2md.DefaultRenderOptions` returns the options of the plain `gpt2md md` command. The fields match the flags: `All`, `Math` (`"dollars"` or `"keep"`), `FrontMatter`, `HeadingLevel`, `ShiftHeadings`, `Number`, `TOC`, `UserLabel` and `AssistantLabel`.
- `RenderOptions.Figure` receives each chart as an SVG document and returns the Markdown for it. When it is nil, the SVG is inline. `gpt2md.SaveFigures(dir, rel, onErr)` returns a function that saves each chart in `dir` and links it as `rel/figure-<hash>.svg`.
- `RenderOptions.OnWidgetError` receives the error of each widget that fails. The widget source stays in the document.
- `gpt2md.LocalizeImages(ctx, client, doc, dir, rel)` downloads the remote images of a document into `dir` and links them as `rel/<file>`.

## Parse data you already have

When you have the page HTML or a JSON export, use `gpt2md.Parse`. It reads HTML or JSON from the first byte:

```go
data, err := os.ReadFile("saved-page.html")
if err != nil {
	log.Fatal(err)
}
conv, err := gpt2md.Parse(data)
if err != nil {
	log.Fatal(err)
}
for _, m := range conv.Messages {
	if m.Visible {
		fmt.Println(m.Role, len(m.Text))
	}
}
fmt.Print(gpt2md.Render(conv, gpt2md.DefaultRenderOptions()))
```

`Conversation.Messages` has every message of the shared branch, in order. `Message.Visible` marks the messages that the share page shows. `Message.Text` is the text as the site sends it. `Message.Markdown()` returns the converted body of one message.

`gpt2md.ParseHTML`, `gpt2md.ParseJSON` and `gpt2md.ParseValue` read one input kind each. `gpt2md.ParseRaw` returns the conversation object with every field.

## Errors

Test the errors with `errors.Is`:

| Error | Meaning |
|---|---|
| `gpt2md.ErrNotFound` | The site answered 404. |
| `gpt2md.ErrBlocked` | The site answered 403 or kept answering 5xx. |
| `gpt2md.ErrRateLimited` | The site kept answering 429. |
| `gpt2md.ErrBadRef` | The input is not a share URL, a share id or a file. |
| `gpt2md.ErrNoConversation` | The input has no conversation data. |

## The packages under pkg

These packages do not depend on the `gpt2md` package, and you can use them alone.

`pkg/mdmath` changes LaTeX math delimiters. It does not change code blocks or code spans:

```go
s := mdmath.ToDollars(`Euler: \( e^{i\pi} + 1 = 0 \)`)
// Euler: $e^{i\pi} + 1 = 0$
```

`pkg/genui` converts component markup in Markdown to plain Markdown:

```go
md := genui.Convert("<card><title>Total: {[1, 2, 3].reduce((a, b) => a + b, 0)}</title></card>\n", genui.Options{})
// **Total: 6**
```

`genui.Options` has `Figure` for charts, `Cite` to resolve `<Cite>` ids to links, and `OnError` for widgets that fail.

`pkg/turbostream` decodes the turbo-stream format of React Router and Remix pages. `turbostream.DecodeHTML` reads a page, and `turbostream.Decode` reads a payload. Both return plain Go values: `map[string]any`, `[]any`, `string`, `float64`, `bool`, `nil` and `time.Time`.
