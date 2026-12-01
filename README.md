# gpt2md

Convert shared chat conversations to clean Markdown.

`gpt2md` is a single pure-Go binary. It reads public gpt2md data
over plain HTTPS, shapes it into clean records, and prints output that pipes
into the rest of your tools. No API key, nothing to run alongside it.

The same package is also a [resource-URI driver](#use-it-as-a-resource-uri-driver),
so a host program like [ant](https://github.com/tamnd/ant) can address
gpt2md as `gpt2md://` URIs.

## Install

```bash
go install github.com/tamnd/gpt2md/cmd/gpt2md@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/gpt2md/releases), or run
the container image:

```bash
docker run --rm ghcr.io/tamnd/gpt2md:latest --help
```

## Usage

```bash
gpt2md page <path>                      # fetch one page as a record
gpt2md page <path> -o json              # as JSON, ready for jq
gpt2md page <path> --template '{{.Body}}'  # just the readable body text
gpt2md links <path>                     # the pages it links to, one per line
gpt2md --help                           # the whole command tree
```

Every command shares one output contract:
`-o table|markdown|json|jsonl|csv|tsv|url|raw`, `--fields` to pick columns,
`--template` for a custom line, and `-n` to limit. The default adapts to where
output goes (a color-aware table on a terminal, JSONL in a pipe), so the same
command reads well by hand and parses cleanly downstream.

This is a fresh scaffold. It ships one example resource type, `page`, wired end
to end. Model the real gpt2md records in `gpt2md/` and declare their
operations in `gpt2md/domain.go`; each one becomes a command, an HTTP
route, and an MCP tool at once.

## Serve it

The same operations are available over HTTP and as an MCP tool set for agents,
with no extra code:

```bash
gpt2md serve --addr :7777    # GET /v1/page/<path>  returns NDJSON
gpt2md mcp                   # speak MCP over stdio
```

## Use it as a resource-URI driver

`gpt2md` registers a `gpt2md` domain the way a program registers a
database driver with `database/sql`. A host enables it with one blank import:

```go
import _ "github.com/tamnd/gpt2md/gpt2md"
```

Then [ant](https://github.com/tamnd/ant) (or any program that links the package)
dereferences `gpt2md://` URIs without knowing anything about gpt2md:

```bash
ant get gpt2md://page/<path>   # fetch the record
ant cat gpt2md://page/<path>   # just the body text
ant ls  gpt2md://page/<path>   # the pages it links to, each addressable
ant url gpt2md://page/<path>   # the live https URL
```

## Development

```
cmd/gpt2md/   thin main: hands cli.NewApp to kit.Run
cli/                 assembles the kit App from the gpt2md domain
gpt2md/                the library: HTTP client, data models, and domain.go (the driver)
docs/                tago documentation site
```

```bash
make build      # ./bin/gpt2md
make test       # go test ./...
make vet        # go vet ./...
```

## Releasing

Push a version tag and GitHub Actions runs GoReleaser, which builds the
archives, Linux packages, the multi-arch GHCR image, checksums, SBOMs, and a
cosign signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps self-disable until their tokens exist, so the first
release works with no extra secrets.

## License

Apache-2.0. See [LICENSE](LICENSE).
