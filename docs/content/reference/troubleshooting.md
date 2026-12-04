---
title: "Troubleshooting"
description: "Common problems and how to fix them."
weight: 40
---

## The site refuses the request

gpt2md stops with this message and exit code 4 when the site answers HTTP 403:

```
gpt2md: the site refused the request; save the page from a browser and pass the file
```

The site sometimes answers a client that is not a browser with a challenge page. Open the share link in a browser, save the page as HTML, and give the file to gpt2md:

```bash
gpt2md md saved-page.html -O chat.md
```

The share page now often answers HTTP 503 with "Details could not be loaded." even in a browser. gpt2md asks the JSON endpoint first, so this usually does not matter. If you forced `--via page`, try `--via auto` or `--via api`.

When the site answers HTTP 5xx after all retries, gpt2md stops with exit code 8 and the message `gpt2md: the site did not answer`. Try again later, or save the page from a browser.

You can also try another User-Agent with `--user-agent`.

## The share is not found

gpt2md stops with `gpt2md: share not found` when both the JSON endpoint and the share page answer HTTP 404. The owner can delete a share or turn it off. Open the link in a private browser window to check that it is still public.

## The argument is not accepted

gpt2md stops with `not a share URL, share id or file` when the argument is not a file that exists and does not hold a share id. A share id is a UUID, such as `11111111-2222-3333-4444-555555555555`. Check the path, or copy the full link from the share dialog.

## No conversation is found

`gpt2md: no conversation found in input` means that the file has no conversation data. This happens when the page is a login page, an error page, or a page that the browser saved before it loaded. Save the page again after it shows the full conversation, or use `gpt2md raw <id> > conversation.json` and convert the JSON file.

## A widget stays as source

A warning such as `gpt2md: widget not converted: ...` means that a widget did not parse or did not evaluate. When it did not evaluate, the document has the widget source in a fenced `svelte` block. When it did not parse, the markup stays in the document as text. In both cases no content is lost. The warning names the expression that failed. You can report it in an issue with the share link.

## A figure or an image does not save

`gpt2md: figure: ...` means that gpt2md could not write an SVG file. The figure is then inline in the document. Check that the `--images` directory is writable.

`gpt2md: image <url>: ...` means that a download failed. The link stays remote. Some image hosts reject requests or need a session.

## An uploaded image shows as a line of text

The files of images that a user uploads are not public, so gpt2md cannot download them. The document has a placeholder line, such as `> Image: file_abc123 (800x600)`. This is expected.

## Formulas do not render

gpt2md writes `$...$` and `$$...$$`. Your Markdown renderer must support this math syntax. Hugo needs the passthrough extension of goldmark, and MkDocs needs arithmatex. If your renderer needs `\( \)` and `\[ \]`, use `--keep-math`.

## The binary is not on your PATH

`go install` puts the binary in `$(go env GOPATH)/bin`, which is `~/go/bin` by default. A release archive leaves it where you unpack it. Add that directory to your `PATH`. See [installation](/getting-started/installation/).
