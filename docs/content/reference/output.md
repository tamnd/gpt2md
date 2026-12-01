---
title: "Output formats"
description: "The output contract of the get and messages commands: formats, fields and templates."
weight: 30
---

The `md` command writes a Markdown document, and the `raw` command writes indented JSON. The record commands, `get` and `messages`, write records through one formatter. This page describes that formatter.

## Formats

Pick a format with `-o`. When you do not set it, gpt2md writes a table to a terminal and JSONL to a pipe.

```bash
gpt2md messages <id> -o table     # a grid for reading
gpt2md messages <id> -o markdown  # a GitHub pipe table (alias: md)
gpt2md messages <id> -o jsonl     # one JSON object per line
gpt2md messages <id> -o json      # one JSON array
gpt2md messages <id> -o csv       # comma-separated values
gpt2md messages <id> -o tsv       # tab-separated values
gpt2md get <id> -o url            # the share URL
gpt2md get <id> -o raw            # the record as compact JSON
```

The `-o markdown` format writes a table of records. To get the conversation as a Markdown document, use `gpt2md md`.

## Records

The `get` record:

| Field | Meaning |
|---|---|
| `id` | The conversation id |
| `title` | The conversation title |
| `model` | The default model of the conversation |
| `source` | The share URL |
| `created`, `updated` | The times of the conversation |
| `messages` | Every message of the shared branch |
| `markdown` | The Markdown document, with the default flags of `md` |

The `messages` record:

| Field | Meaning |
|---|---|
| `id` | The message id |
| `index` | The position on the shared branch, from 0 |
| `role` | `user`, `assistant`, `tool` or `system` |
| `author` | The tool name, for tool messages |
| `recipient` | `all` for a message to the reader, or the name of the tool that the message calls |
| `content_type` | `text`, `multimodal_text`, `code`, `execution_output`, `thoughts` and others |
| `hidden` | The site hides the message |
| `visible` | The share page shows the message in the main thread |
| `text` | The message text as the site sends it, before conversion |
| `images`, `attachments`, `references`, `thoughts`, `sources` | The parts of the message |

The table shows a subset of these fields. JSON and JSONL show all of them.

## Columns

`--fields` picks the columns and their order for `table`, `markdown`, `csv` and `tsv`:

```bash
gpt2md messages <id> -o csv --fields index,role,visible
```

`--no-header` drops the header row.

## Templates

`--template` applies a Go template to each record. The field names are the JSON keys:

```bash
gpt2md get <id> --template '{{.title}} {{.source}}'
gpt2md messages <id> --template '{{.index}} {{.role}}'
gpt2md get <id> --template '{{.markdown}}' > chat.md
```

## Color

On a terminal, the `table` and JSON formats have color. In a pipe, the output is plain. Set `--color always` or `--color never` to force the choice. gpt2md also respects `NO_COLOR`.
