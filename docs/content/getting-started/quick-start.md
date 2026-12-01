---
title: "Quick start"
description: "Fetch your first record with gpt2md."
weight: 30
---

Once `gpt2md` is on your `PATH`, fetch a page. The argument is the path
of the page on chatgpt.com (everything after the host), or a full URL:

```bash
gpt2md page <path>
```

By default you get an aligned table. Ask for JSON when you want to pipe it:

```bash
$ gpt2md page <path> -o json
[
  {
    "id": "<path>",
    "url": "https://chatgpt.com/<path>",
    "title": "<path>",
    "body": "..."
  }
]
```

## Shape the output

The same flags work on every command:

```bash
gpt2md page <path> --fields id,url        # keep only these columns
gpt2md page <path> --template '{{.Body}}' # just the body text
gpt2md page <path> -o jsonl | jq .url     # one object per line, into jq
```

`-o` takes `table`, `markdown`, `list`, `json`, `jsonl`, `csv`, `tsv`, `url`, or
`raw`. Left to `auto`, it prints a table to a terminal and JSONL into a pipe, so
the same command reads well by hand and parses cleanly downstream. See
[output formats](/reference/output/) for the full contract.

## Follow the links

`links` lists the pages a page links to, and each one is a path you can fetch in
turn:

```bash
gpt2md links <path> -n 10                 # the first ten links
gpt2md links <path> -o url                # just the URLs
gpt2md links <path> -o url | head -3 | xargs -n1 gpt2md page
```

## Search for a page

`search` takes a free-text query and returns matching pages as stubs, each a path
you can fetch in turn:

```bash
gpt2md search <query>                     # matching pages
gpt2md search <query> -n 5 -o url         # the first five, as URLs
```

## Serve it instead

The same operations are available over HTTP and to agents over MCP:

```bash
gpt2md serve --addr :7777 &
curl -s 'localhost:7777/v1/page/<path>'          # NDJSON, one record per line
gpt2md mcp                                # MCP over stdio: page, links, search
```

## What to build next

This scaffold ships one example type, `page`, wired end to end so the whole
chain works today. To make it really about gpt2md, model the records you
care about in `gpt2md/` and declare their operations in
`gpt2md/domain.go`. Each one you add shows up as a command here, a route
under `serve`, and a tool under `mcp`, with no extra wiring. The
[guides](/guides/) cover the common jobs.
