---
title: "Conversion rules"
description: "How each part of a shared conversation becomes Markdown."
weight: 15
---

This page describes the document that `gpt2md md` writes. The `markdown` field of the `get` record uses the same rules with the default flags.

## Front matter

The document starts with a YAML block:

```yaml
---
title: "Loan payments"
source: https://chatgpt.com/share/<id>
conversation_id: <id>
model: <model slug>
created: 2025-12-01T11:53:20Z
updated: 2025-12-01T11:55:00Z
turns: 2
---
```

- `title` is always present and always quoted.
- `source` is the share URL. For a file input, gpt2md builds it from the conversation id.
- `model` is the default model of the conversation.
- `created` and `updated` are RFC 3339 times in UTC.
- `turns` is the number of role headings in the document.
- gpt2md leaves out a field that has no value, except `title` and `turns`.

`--no-front-matter` removes the block.

## Which messages are shown

A conversation can have branches. gpt2md uses the branch that the share page shows.

By default, the document has the messages that a reader sees on the share page:

- the user messages, and
- the assistant answers to the reader.

gpt2md skips system messages, hidden messages, tool calls, tool output, reasoning, saved context and the short status lines that the page shows in its reasoning panel. Long answers arrive as hidden streaming fragments, and the final message holds the full text, so the document has each answer once.

With `--all`, the document also has:

- tool calls, in a `<details>` block with the summary `Tool call: <tool name>`,
- tool output, in a `<details>` block with the summary `Tool output`, cut at 20000 bytes,
- reasoning summaries, in a `<details>` block with the summary `Reasoning`,
- the reasoning time line, in italics,
- status lines, as block quotes.

System messages, saved context and the hidden streaming fragments are never shown.

## Headings

The document title is a level 1 heading with the conversation title. When the conversation has no title, the heading is `Conversation`.

Each turn gets a role heading at level 2. Consecutive messages from one side go under one heading. `--heading-level` sets another level from 1 to 5. `--user-label` and `--assistant-label` change the heading text. `--number` adds a number to each heading, as in `## 1. User`. `--toc` writes a list of links to the turns after the title and sets `--number`, so each heading has a unique anchor.

The headings inside a message move down so that the highest one is one level below the role heading. An answer with `# Answer` under `## Assistant` gets `### Answer`. No heading goes deeper than level 6. Lines in code blocks and in `$$` blocks do not change. `--no-shift-headings` turns this step off.

## Math

gpt2md changes the LaTeX math delimiters to the dollar form that GitHub, GitLab, Obsidian, pandoc, MkDocs and Hugo accept:

| Source | Result |
|---|---|
| `\( x^2 \)` | `$x^2$` |
| `\[ x = y \]` on its own line | a `$$` line, the formula, and a `$$` line |
| `\[ x = y \]` inside a line of text | `$$x = y$$` on that line |

- The `$` signs touch the formula on both sides, because GitHub needs that.
- A display block inside a list item keeps the indent of the item.
- Blank lines inside a display formula are removed, because a blank line ends the block in Markdown.
- Text after a closing `\]` on the same line moves to the next line.
- A `\\` before a parenthesis is a LaTeX line break and does not start a formula.
- An inline formula does not continue across a blank line.
- Fenced code blocks and inline code spans do not change.
- A dollar sign in prose, as in `costs $5`, does not change.

`--keep-math` turns this step off. The rule also applies to the reasoning blocks of `--all`.

## Citations

The site marks some spans of an answer as references. gpt2md replaces each span:

| Reference | Result |
|---|---|
| a web page or a group of web pages | ` ([title](url); [title](url))` |
| an entity | the display name |
| an image group | the images as Markdown images |
| a sources footnote or a hidden reference | nothing |
| any other type | its alt text |

When a source has no title, gpt2md uses the host name as the link text.

Some answers have `<Cite refs={[...]}/>` tags. gpt2md finds the ids in the citation data of the message metadata and writes `([label](url))`. A tag with no known id is removed.

After that, gpt2md removes the private-use marker characters that the site puts around citations, and the older `【12†source】` markers.

## Links

gpt2md removes all `utm_*` parameters from every URL in the text and in the citations. When no parameter is left, the `?` goes too. Other parameters and the fragment keep their order.

## Widgets

Some answers hold component markup that the chat app shows as cards, grids, tables and charts. The markup looks like Svelte: lowercase tags, `{expr}` values, `{#each list as item, i}` loops, `{#if cond}` and `{:else}` branches, and `{@body ...}` lines with JavaScript statements that run before the widget. gpt2md parses the markup and evaluates the expressions with goja, a JavaScript engine in Go.

A widget starts on a line that begins with one of these tags: `card`, `grid`, `box`, `row`, `column`, `stack`, `svg`, `table`, `title`, `caption`, `text`, `divider`, `slider`, `tabs`, `chart`, `list`. Markup in fenced code blocks does not change.

| Markup | Result |
|---|---|
| `title`, `b`, `strong` | bold text |
| `caption`, `em`, `i` | italic text |
| `text` and other containers | plain text, one block for each part |
| `grid` | a list, one item for each child |
| `table` with `table-row` and `table-cell` (or `tr`, `th`, `td`) | a Markdown table with the first row as the header |
| `math` | `$...$`, or `$$...$$` with the `display` attribute |
| `icon` with an arrow or check name | the matching symbol |
| `svg` | an SVG figure |
| `slider`, `select`, `toggle`, `button`, `input` | removed |

Interactive state, such as `useState`, has its initial value. When a widget has interactive controls, gpt2md adds this line after it: *Interactive in the original. Shown at the initial setting.*

### Figures

Each `svg` element becomes a standalone SVG document. gpt2md adds the SVG namespace, gives a size from the view box when the width is a percentage, sets a default font, removes event handlers, and changes camel-case attribute names to their SVG form.

- With `--images DIR`, gpt2md saves each figure as `figure-<hash>.svg` in DIR and writes an image link such as `![Figure 1](images/figure-b0fb090a70c5.svg)`. When you also set `-O`, the path is relative to the output file. The hash comes from the SVG content, so the same chart gets the same file name each time.
- Without `--images`, the SVG is inline in the document.
- An SVG that has no text and has a view box side of 24 units or less is a decorative mark, such as an icon or a connector line. gpt2md drops it.

### Widgets that fail

When an expression in a widget fails, gpt2md keeps the widget source and its `{@body}` lines in a fenced `svelte` block. When the markup does not parse, for example because a tag has no end, the text stays as it is. In both cases gpt2md writes a warning to standard error:

```
gpt2md: widget not converted: genui: {missing.value}: ReferenceError: missing is not defined at <eval>:1:24(1)
```

## Images and attachments

- An image with a public URL becomes `![alt](url)`. When there is no alt text, the alt text is `image`.
- With `--images DIR`, gpt2md downloads each remote image into DIR and rewrites the link. The file name is a hash of the URL and an extension from the content type, so a second run uses the files that it saved before. When a download fails, the link stays remote and a warning goes to standard error.
- The files of uploaded user images are not public. gpt2md writes a placeholder line with the file id and the size, for example `> Image: file_abc123 (800x600)`. A generated image with a prompt gets `. Prompt: <prompt>` at the end of the line.
- A file attachment becomes a line such as `> Attachment: report.pdf (application/pdf, 1.2 MB)`.

## Text cleanup

- Line endings become `\n`.
- Trailing spaces and tabs are removed. A two-space hard line break stays.
- A run of blank lines becomes one blank line.
- Code blocks do not change.
