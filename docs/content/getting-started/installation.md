---
title: "Installation"
description: "Install joel from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/joelonsoftware-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `joel` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/joelonsoftware-cli/cmd/joel@latest
```

That puts `joel` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/joelonsoftware-cli
cd joelonsoftware-cli
make build        # produces ./bin/joel
./bin/joel version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/joel:latest --help
```

## Checking the install

```bash
joel version
```

prints the version and exits.
