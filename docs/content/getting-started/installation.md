---
title: "Installation"
description: "Install gpt2md from a release, with go install, from source, or as a container image."
weight: 20
---

## Prebuilt binaries

Each [release](https://github.com/tamnd/gpt2md/releases) has archives for Linux, macOS, Windows and FreeBSD, and deb, rpm and apk packages for Linux. Download the archive for your system, unpack it, and put `gpt2md` on your `PATH`. Each release has a `checksums.txt` file with a keyless [cosign](https://docs.sigstore.dev/) signature, so you can verify the files before you run them.

## With Go

```bash
go install github.com/tamnd/gpt2md/cmd/gpt2md@latest
```

This command puts `gpt2md` in `$(go env GOPATH)/bin`. That directory is `~/go/bin` by default. Make sure that it is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/gpt2md
cd gpt2md
make build        # writes ./bin/gpt2md
./bin/gpt2md version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/gpt2md:latest md https://chatgpt.com/share/<id>
```

To write files from the container, mount a directory and run the command in it:

```bash
docker run --rm -v "$PWD:/work" -w /work ghcr.io/tamnd/gpt2md:latest \
  md https://chatgpt.com/share/<id> -O chat.md --images images
```

The image runs as a user with id 10001. That user must be able to write to the mounted directory.

## Check the install

```bash
gpt2md version
```

This command prints the version, the commit, the build date and the platform.
