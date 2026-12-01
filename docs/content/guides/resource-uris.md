---
title: "Resource URIs"
description: "Use gpt2md as a database/sql-style driver so a host program can address shared conversations as gpt2md:// URIs."
weight: 30
---

`gpt2md` is a command line tool, and the `gpt2md` Go package is also a small driver. The driver makes shared conversations addressable as resource URIs. A host program registers it in the same way that a program registers a database driver with `database/sql`. The host can then read `gpt2md://` URIs and does not need to know how gpt2md fetches a share page.

The host that does this today is [ant](https://github.com/tamnd/ant), a single binary that puts one URI namespace over a family of site tools. The examples below use `ant`. Any program that links the package gets the same behavior.

## Mount the driver

A host enables the driver with one blank import:

```go
import _ "github.com/tamnd/gpt2md/gpt2md"
```

The `init` function of the package registers a domain with the scheme `gpt2md`. The domain matches links on the hosts `chatgpt.com` and `chat.openai.com`. The standalone `gpt2md` binary does not change.

## Address a conversation

A URI has the form `scheme://type/id`. The domain has one type:

| URI | What it is |
|---|---|
| `gpt2md://share/<id>` | a shared conversation, keyed by its share id |

```bash
ant get gpt2md://share/<id>                   # the conversation record
ant cat gpt2md://share/<id>                   # the Markdown document
ant ls  gpt2md://share/<id>                   # the messages of the conversation
ant url gpt2md://share/<id>                   # https://chatgpt.com/share/<id>
ant resolve https://chatgpt.com/share/<id>    # the link, as gpt2md://share/<id>
```

- `get` uses the `get` operation. It is the resolver for the `share` type.
- `cat` prints the body of the record. The body is the `markdown` field, which has the document with the default flags of `gpt2md md`.
- `ls` uses the `messages` operation. It lists the messages that the share page shows.
- `url` and `resolve` need no network. The domain turns a share link into a share id and back. It accepts the same link forms as the command line: `https://chatgpt.com/share/<id>`, `https://chat.openai.com/share/<id>`, longer paths such as `/share/e/<id>`, and links with a query string.

A link that has no share id is a usage error.

## The same code in each place

The driver and the binary share one definition for each operation in `gpt2md/domain.go`. The `get` operation answers `gpt2md get` on the command line, `GET /v1/get/<id>` under `gpt2md serve`, the `get` tool under `gpt2md mcp`, and `ant get gpt2md://share/<id>` through a host. All of them use the same handler and the same client.

The `md` and `raw` commands are not operations. They exist only in the `gpt2md` binary.
