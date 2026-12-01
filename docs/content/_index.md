---
title: "gpt2md"
description: "Convert shared chat conversations to clean Markdown."
heroTitle: "Shared chat conversations, as Markdown files"
heroLead: "gpt2md reads a public share link, a saved share page or a JSON export, and writes one Markdown document with front matter, formulas, tables, charts and clean links. One Go binary, no account and no API key."
heroPrimaryURL: "/getting-started/quick-start/"
heroPrimaryText: "Get started"
---

`gpt2md` converts a shared chat conversation into a Markdown file that you can keep in a notes repository, review in a pull request, or publish with a static site generator.

```bash
gpt2md md https://chatgpt.com/share/<id> -O chat.md               # one conversation, one file
gpt2md md https://chatgpt.com/share/<id> -O chat.md --images img  # charts and images as local files
gpt2md md saved-page.html --all                                    # a saved page, with tool calls and reasoning
gpt2md messages <id> -o table                                      # the messages as records
```

## What you get

- YAML front matter with the title, the source URL, the model, the dates and the number of turns.
- One `## User` or `## Assistant` heading for each turn. The headings of an answer nest below it.
- Formulas as `$...$` and `$$...$$`, so GitHub, Obsidian, Hugo and pandoc show them.
- Citation markers as Markdown links, and links with no `utm_*` tracking parameters.
- Answer widgets (cards, grids, tables and SVG charts) as plain text, lists, Markdown tables and SVG files.

## Two ways to use it

- **As a command.** Start with the [quick start](/getting-started/quick-start/).
- **As a Go library.** Load, parse and render conversations in your own program. See [using the library](/guides/using-the-library/).

The `gpt2md` package is also a resource-URI driver, so a host such as [ant](https://github.com/tamnd/ant) can address a shared conversation as `gpt2md://share/<id>`. See [resource URIs](/guides/resource-uris/).

## Where to go next

- Read the [introduction](/getting-started/introduction/), then the [quick start](/getting-started/quick-start/).
- To install the binary, see [installation](/getting-started/installation/).
- To learn how each part of a conversation becomes Markdown, see the [conversion rules](/reference/conversion/).
- For every command and flag, see the [CLI reference](/reference/cli/).
