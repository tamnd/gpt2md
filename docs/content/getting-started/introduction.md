---
title: "Introduction"
description: "What gpt2md does and how it is built."
weight: 10
---

gpt2md converts a public shared chat conversation into one Markdown document.

A shared conversation is a public web page. The page keeps the text of the conversation in a serialized data stream, and a browser script turns that stream into the page. When you copy text from the browser, the formulas become rendered output and the tables and charts lose their structure. gpt2md reads the data stream and writes the conversation as Markdown that keeps the formulas, code, tables, links and charts.

## What it reads

- A share URL, such as `https://chatgpt.com/share/<id>`. Links on `chat.openai.com` work too.
- A bare share id, which is a UUID.
- A share page that you saved from a browser.
- A JSON export of a conversation.
- Standard input, when you give `-` as the argument.

## What it writes

The `md` command writes one Markdown document. The document has YAML front matter, a title heading, and one role heading for each turn. The [conversion rules](/reference/conversion/) describe each step.

The `get` and `messages` commands write records in table, JSON, JSONL, CSV and other formats. The `raw` command prints the decoded conversation data with every field that the site sends.

## How it is built

- The **`gpt2md` package** has the HTTP client, the parser and the renderer. The client reads the share from the JSON endpoint and falls back to the share page. It sends a browser-form User-Agent, waits between requests, and retries server errors.
- **`pkg/turbostream`** decodes the turbo-stream format that the share page uses to send its data.
- **`pkg/mdmath`** changes LaTeX math delimiters to `$` and `$$`.
- **`pkg/genui`** converts the component markup of some answers to Markdown. It evaluates the JavaScript expressions in the markup with goja, a JavaScript engine in Go.
- **`gpt2md/domain.go`** declares the `get` and `messages` operations on the [any-cli/kit](https://github.com/tamnd/any-cli) framework. Each operation is a command, an HTTP route under `serve`, an MCP tool under `mcp`, and a resource-URI operation.
- **`cli/`** adds the `md`, `raw` and `version` commands.

## Scope

gpt2md reads conversations that are already public. It does not log in, and it cannot read private conversations. The files of images that a user uploaded are not public, so the document shows a placeholder line for them.

Next, [install it](/getting-started/installation/) and take the [quick start](/getting-started/quick-start/).
