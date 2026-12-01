---
title: "Installation"
description: "Install gpt2md from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/gpt2md/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `gpt2md` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/gpt2md/cmd/gpt2md@latest
```

That puts `gpt2md` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/gpt2md
cd gpt2md
make build        # produces ./bin/gpt2md
./bin/gpt2md version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/gpt2md:latest --help
```

## Checking the install

```bash
gpt2md version
```

prints the version and exits.
