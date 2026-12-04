---
title: "Configuration"
description: "Network settings, the User-Agent, the data directory and the environment."
weight: 20
---

gpt2md needs no configuration. It reads public pages with no account. This page lists the settings that you can change.

## Network defaults

All commands take the global flags `--rate`, `--retries` and `--timeout`. These are the defaults:

| Setting | Value |
|---|---|
| Gap between requests (`--rate`) | 1 s |
| Retries (`--retries`) | 3, on network errors, HTTP 429 and HTTP 5xx |
| Backoff | 1 s, 2 s, 3 s |
| Timeout for each request (`--timeout`) | 30 s |
| User-Agent | browser form, ending in a `gpt2md/<version>` token |

With `--images`, the image downloads use the same client, so they also wait between requests. A program that uses the library and calls `gpt2md.NewClient` gets a 500 ms gap and a 60 s timeout. It can change both.

## How a share is fetched

For a share URL or id, gpt2md sends a GET to the JSON endpoint `https://chatgpt.com/backend-api/share/<id>` with `Accept: application/json`. If that fails (for example with 403, 404 or 5xx after the retries), or the answer is not a conversation object, it fetches the HTML share page `https://chatgpt.com/share/<id>`. When both answer 404, the error is `share not found`. Use `--via api` or `--via page` on `md` and `raw` to use one path only.

## User-Agent

The share pages reject the plain User-Agent of a command line tool. The default User-Agent has the form of a browser string and ends with a token that names the tool and its home page:

```
Mozilla/5.0 (...) Chrome/131.0 Safari/537.36 gpt2md/<version> (+https://github.com/tamnd/gpt2md)
```

Set another value with `--user-agent` on `md` or `raw`:

```bash
gpt2md md <id> --user-agent 'my-archiver/1.0'
```

## The data directory

The kit framework keeps its caches under one data directory. gpt2md does not cache share pages in this version. The directory is the first of these that is set:

1. `--data-dir`
2. `GPT2MD_DATA_DIR`
3. `$XDG_DATA_HOME/gpt2md`
4. `~/.local/share/gpt2md`

## Environment variables

| Variable | Effect |
|---|---|
| `GPT2MD_DATA_DIR` | The data directory |
| `GPT2MD_CONFIG_DIR` | The configuration directory. The default is `$XDG_CONFIG_HOME/gpt2md` or `~/.config/gpt2md`. |
| `NO_COLOR` | No color in the output |
| `COLUMNS` | The width of the table output |

## Records in a store

`--db` writes each record that `get` or `messages` emits into a store, while the command prints its output:

```bash
gpt2md messages <id> --db chats.db
```
