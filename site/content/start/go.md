---
title: Go
weight: 5
description: Read documents inside a Go program with the go-fast module.
---

```sh
go get github.com/go-fast-docs/go-fast
```

The module needs Go 1.26 or later. It depends on the go-fast libraries and the standard library alone, and uses no cgo.

## Read one file

An `Extractor` reads any kind of file. Its zero value is ready to use, and several goroutines can share it:

```go {run=true}
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-fast-docs/go-fast"
	"github.com/go-fast-docs/go-fast-core"
)

func main() {
	f, err := os.Open("report.docx")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var e gofast.Extractor
	doc, err := e.Extract(ctx, f, info.Size(), &gofastcore.Options{Name: "report.docx"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(doc.Metadata.Title)
	for _, part := range doc.Parts {
		for _, block := range part.Blocks {
			if block.Kind == gofastcore.KindHeading {
				fmt.Println(block.Level, block.Text)
			}
		}
	}
}
```

```text {output=true filename="Output"}
Annual report 2025
1 Annual report 2025
1 Visitors
1 Plans for 2026
```

- **The input is an `io.ReaderAt` and its size**: a file, or a `bytes.Reader` for bytes in memory.
- **`Options.Name` helps to tell the kind of file.** Leave it out if you do not know it, and the content decides.
- **The time limit is yours to set**, with a context. The command, and the packages for Python and Node.js, set 30 seconds; the Go package sets none. A program that reads files from strangers must set one.

## Markdown, HTML, text and JSON

A `Document` writes itself:

```go
md := doc.Markdown()
text := doc.Text()
err := doc.WriteJSON(w, nil)
```

## Errors

An error means that nothing usable came out. Compare it with the values of `gofastcore`:

```go
switch {
case errors.Is(err, gofastcore.ErrPasswordRequired):
	// ask for a password, and set Options.Password
case errors.Is(err, gofastcore.ErrUnsupported):
	// no library reads this kind of file
case errors.Is(err, gofastcore.ErrMalformed):
	// too damaged to read
case errors.Is(err, gofastcore.ErrLimitExceeded):
	// passed one of Options.Limits
}
```

A file that is damaged in part gives a document and [warnings](../../model/warnings/), not an error.

## One kind of file only

If your program reads a single kind of file, use its library alone. The function and its result have the same form in each:

| Files | Library |
|---|---|
| PDF, XPS | [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf) |
| Word, Excel, PowerPoint, Visio (2007 and later) | [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml) |
| Word, Excel, PowerPoint (before 2007) | [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin) |
| OpenDocument | [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf) |
| RTF | [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf) |
| Mail, calendars, contacts | [go-fast-email](https://github.com/go-fast-docs/go-fast-email) |
| HTML, Markdown, EPUB, CSV, JSON and other text | [go-fast-html](https://github.com/go-fast-docs/go-fast-html) |
| XML | [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml) |

The full reference is on pkg.go.dev: [go-fast](https://pkg.go.dev/github.com/go-fast-docs/go-fast) and [go-fast-core](https://pkg.go.dev/github.com/go-fast-docs/go-fast-core), which has the document and the options.
