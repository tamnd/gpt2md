---
title: "Quick start"
description: "Convert your first shared conversation with gpt2md."
weight: 30
---

You need the share link of a public conversation. In the chat app, open the share dialog and copy the link. It looks like `https://chatgpt.com/share/<id>`.

## Write Markdown

```bash
gpt2md md https://chatgpt.com/share/<id>
```

The command prints the document to standard output. To write a file, add `-O`:

```bash
gpt2md md https://chatgpt.com/share/<id> -O chat.md
```

You can also give the share id alone:

```bash
gpt2md md <id> -O chat.md
```

The file starts with YAML front matter and a title heading. Each turn follows under a `## User` or `## Assistant` heading:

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

## Keep the charts and images

Some answers have charts. Without a flag, gpt2md puts each chart in the document as inline SVG. With `--images`, it saves each chart as an SVG file and downloads the remote images into the same directory:

```bash
gpt2md md <id> -O notes/chat.md --images notes/images
```

The links in `notes/chat.md` are relative to the file, for example `images/figure-b0fb090a70c5.svg`. See [saving figures and images](/guides/figures-and-images/).

## Change the layout

```bash
gpt2md md <id> --toc                              # a table of contents with numbered turns
gpt2md md <id> --no-front-matter                  # no YAML block
gpt2md md <id> --heading-level 3                  # ### User and ### Assistant
gpt2md md <id> --user-label Q --assistant-label A # other heading text
gpt2md md <id> --keep-math                        # keep \( \) and \[ \]
gpt2md md <id> --all                              # tool calls and reasoning in <details> blocks
```

## When the site refuses the request

Sometimes the site answers with HTTP 403. Open the share link in a browser, save the page as HTML, and give the file to gpt2md:

```bash
gpt2md md saved-page.html -O chat.md
```

## Read the messages as records

```bash
gpt2md messages <id> -o table             # one row per message
gpt2md messages <id> --all -o jsonl       # also tool calls, tool output and hidden messages
gpt2md get <id> -o json                   # the conversation as one JSON record
gpt2md raw <id> > conversation.json       # the decoded data with every field
```

The [output formats](/reference/output/) page describes `-o`, `--fields` and `--template`.
