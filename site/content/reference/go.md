---
title: Go packages
weight: 8
description: The packages of the go-fast modules for Go, and what each is for.
---

```sh
go get github.com/go-fast-docs/go-fast
```

[Getting started with Go](../../start/go/) has a whole program. The full reference is on pkg.go.dev.

## The packages

| Package | What it is for |
|---|---|
| [`gofast`](https://pkg.go.dev/github.com/go-fast-docs/go-fast) | Reads a file of any kind, and the files of an archive. |
| [`gofastcore`](https://pkg.go.dev/github.com/go-fast-docs/go-fast-core) | The document, the options, the errors and the warnings, and the writers for JSON, Markdown, HTML and text. |

Each format has a library of its own with the same functions, for a program that reads one kind of file: [Go](../../start/go/#one-kind-of-file-only) lists them.

## The most used parts of `gofast`

| Name | What it does |
|---|---|
| `Extractor` | Reads documents. Its zero value is ready, and several goroutines can share it. |
| `Extractor.Extract` | Reads one document from an `io.ReaderAt`. |
| `Extractor.Walk` | Reads the files of an archive one by one. |
| `Detect` | Says what kind of file it is, from the name, the media type and the content. |

## The most used parts of `gofastcore`

| Name | What it does |
|---|---|
| `Options` | The name, the password, the pictures, the limits and more, for one file. |
| `Limits` | `MaxInputBytes`, `MaxDecodedBytes`, `MaxTextBytes` and `MaxDepth`: [Limits](../limits/). |
| `Document` | The document, with `Markdown`, `HTML`, `Text`, `WriteMarkdown`, `WriteHTML` and `WriteJSON`. |
| `Document.AllWarnings` | Goes through the warnings of the document and of its parts. |
| `RenderOptions` | What Markdown, HTML and text have in them, as the options of the command. |
| `ErrMalformed`, `ErrUnsupported` and others | [Errors](../errors/), to compare with `errors.Is`. |

## What to know

- **Set a deadline.** `Extract` has no time limit of its own.
- **Versions.** The modules are before version 1. A new minor version can change the API, and the [change log](https://github.com/go-fast-docs/go-fast/blob/main/CHANGELOG.md) says how. The JSON states the version of its form in `schema_version`.
- **No cgo, no dependencies.** The modules need the standard library and each other.
