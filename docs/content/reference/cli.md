---
title: "CLI"
description: "Every command and its flags."
weight: 10
---

```
gpt2md <command> [arguments] [flags]
```

Run `gpt2md <command> --help` to see the flags of a command.

## Commands

| Command | What it does |
|---|---|
| `md <ref>` | Write a conversation as Markdown |
| `raw <ref>` | Print the decoded conversation data as JSON |
| `get <ref>` | Read a conversation as one record |
| `messages <ref>` | List the messages of a conversation |
| `serve` | Serve `get` and `messages` over HTTP as NDJSON |
| `mcp` | Run as an MCP server over stdio, with `get` and `messages` as tools |
| `version` | Print version information |
| `completion <shell>` | Print a shell completion script |

## The ref argument

Each command that reads a conversation takes one `ref` argument. gpt2md reads it in this order:

1. `-` reads standard input.
2. A path to a file that exists reads that file. A file that starts with `{` or `[` is JSON. Any other file is a share page.
3. A share URL or a share id fetches the share. gpt2md asks the JSON endpoint `https://chatgpt.com/backend-api/share/<id>` first, and fetches the HTML share page when the endpoint fails or does not answer with a conversation. `--via` on `md` and `raw` picks one of the two. gpt2md accepts `https://chatgpt.com/share/<id>`, `https://chat.openai.com/share/<id>`, the same URLs with no scheme, longer paths such as `/share/e/<id>`, and URLs with a query string.

Any other value is a usage error.

## md

```
gpt2md md <url|id|file|-> [flags]
```

Write the conversation as one Markdown document. The [conversion rules](/reference/conversion/) describe the document.

| Flag | Default | Meaning |
|---|---|---|
| `-O, --out FILE` | standard output | Write to FILE. |
| `--all` | off | Also write tool calls, tool output and reasoning in collapsed blocks. |
| `--keep-math` | off | Keep the `\( \)` and `\[ \]` math delimiters. |
| `--no-front-matter` | off | Do not write the YAML front matter. |
| `--no-shift-headings` | off | Do not nest the headings of a message under its role heading. |
| `--heading-level N` | `2` | Level of the role headings, from 1 to 5. |
| `--number` | off | Number the turns, as in `## 1. User`. |
| `--toc` | off | Write a table of contents after the title. This sets `--number`. |
| `--user-label TEXT` | `User` | Heading text for user turns. |
| `--assistant-label TEXT` | `Assistant` | Heading text for assistant turns. |
| `--images DIR` | off | Save charts as SVG files in DIR, download remote images into DIR, and link them locally. |
| `--user-agent UA` | browser form | Send this User-Agent. |
| `--via MODE` | `auto` | How to fetch a share. `auto` asks the JSON endpoint and falls back to the share page, `api` asks only the endpoint, and `page` fetches only the page. |

When you set `-O` and `--images`, the links in the document are relative to the directory of the output file. Warnings about widgets, figures and images go to standard error.

## raw

```
gpt2md raw <url|id|file|-> [--user-agent UA] [--via auto|api|page]
```

Print the conversation object as the site sends it, as indented JSON. Use it to see fields that gpt2md does not model, or to save a JSON copy that you can convert later with `gpt2md md`.

## get

```
gpt2md get <url|id> [output flags]
```

Emit the conversation as one record. The `get` and `messages` commands take a share URL or a share id only. They do not read local files, because `serve` and `mcp` expose the same operations to remote clients. Use `md` or `raw` for a saved page or a JSON file. The record has `id`, `title`, `model`, `source`, `created`, `updated`, `messages` and `markdown`. The `markdown` field holds the document in the default form.

## messages

```
gpt2md messages <url|id> [--all] [output flags]
```

Emit one record for each message of the shared branch. Without `--all`, the command emits only the messages that the share page shows. With `--all`, it also emits tool calls, tool output, reasoning and hidden messages. The table columns are `id`, `index`, `role`, `recipient`, `type`, `hidden`, `visible` and `text`.

## serve and mcp

```bash
gpt2md serve --addr :7777
curl -s localhost:7777/v1/get/<id>              # one JSON record
curl -s localhost:7777/v1/messages/<id>         # NDJSON, one message per line
curl -s 'localhost:7777/v1/messages/<id>?all=true'
gpt2md mcp                                      # MCP over stdio
```

`serve` listens on `:8080` by default. It also answers `/healthz` and `/v1/openapi.json`. The `md` and `raw` commands are not available over HTTP or MCP.

## Global flags

The record commands use these flags. `md` and `raw` accept them, but they do not use `--rate`, `--retries` or `--timeout` in this version. See [configuration](/reference/configuration/).

| Flag | Meaning |
|---|---|
| `-o, --output` | Output format: `auto`, `table`, `markdown`, `json`, `jsonl`, `csv`, `tsv`, `url`, `raw` |
| `--fields` | Comma-separated columns to show |
| `--template` | Go template applied to each record |
| `--no-header` | Omit the header row |
| `-n, --limit` | Stop after N records. 0 means no limit. |
| `--rate` | Minimum delay between requests |
| `--retries` | Retry attempts on rate limits or 5xx answers |
| `--timeout` | Timeout for each request |
| `--data-dir` | Override the data directory |
| `--db` | Also write every record into a store, such as `out.db` |
| `-v, --verbose` | Increase verbosity. You can repeat it. |
| `-q, --quiet` | Suppress progress output |
| `--color` | `auto`, `always` or `never` |

## Exit codes

All commands exit with 0 on success, 2 for a bad argument, 4 when the site refuses the request, 5 when the site limits the rate, 6 when the share does not exist, 8 when the site does not answer after the retries, and 1 for other errors.
