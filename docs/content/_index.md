---
title: "gpt2md"
description: "Convert shared chat conversations to clean Markdown."
heroTitle: "gpt2md, from the command line"
heroLead: "Convert shared chat conversations to clean Markdown. One pure-Go binary, no API key, output that pipes into the rest of your tools, and a resource-URI driver other programs can address."
heroPrimaryURL: "/getting-started/quick-start/"
heroPrimaryText: "Get started"
---

`gpt2md` reads public gpt2md data over plain HTTPS, shapes it into
clean records, and gets out of your way.

```bash
gpt2md page <path>            # fetch one page as a record
gpt2md page <path> -o json    # as JSON, ready for jq
gpt2md links <path>           # the pages it links to, each addressable
gpt2md serve --addr :7777     # the same operations over HTTP
```

There is nothing to sign up for and nothing to run alongside it. Output adapts
to where it goes: an aligned table on your terminal, JSONL the moment you pipe
it somewhere.

## Two ways to use it

- **As a command** for reading gpt2md by hand or in a script. Start with
  the [quick start](/getting-started/quick-start/).
- **As a resource-URI driver** so a host like
  [ant](https://github.com/tamnd/ant) can address gpt2md as
  `gpt2md://` URIs and follow links across sites. See
  [resource URIs](/guides/resource-uris/).

Both are the same code: one operation, declared once, is a CLI command, an HTTP
route, an MCP tool, and a URI dereference.

## Where to go next

- New here? Read the [introduction](/getting-started/introduction/), then the
  [quick start](/getting-started/quick-start/).
- Installing? See [installation](/getting-started/installation/).
- Doing a specific job? The [guides](/guides/) are task-first.
- Need every flag? The [CLI reference](/reference/cli/) is the full surface.
