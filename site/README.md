# The documentation site

The pages of <https://go-fast-docs.github.io/go-fast/>, in Markdown under `content`. [Hugo](https://gohugo.io) builds them with the [Hextra](https://github.com/imfing/hextra) theme, which is a Go module; nothing else is needed. This folder is a module of its own, so the theme is no dependency of go-fast.

```
go run ./internal/docsite/samples site/static/samples    # the sample files, from the top of the repository
cd site && hugo server                                   # the site at http://localhost:1313/go-fast/
```

**The examples are tests.** `go test ./internal/docsite` runs each block of code marked `{run=true}`, in a folder with the sample files, and compares what it prints with the block marked `{output=true filename="Output"}` after it. A block of JSON named after a value (`{filename="report.docx: parts[0].blocks[2]"}`) is compared with that value. The same test fails where a field of the document model has no description. After a change of what gofast gives, `go test ./internal/docsite -update` writes the outputs anew: read the difference before you commit it.

The logo, the banner and the colours are those of [`brand` in go-fast-docs/.github](https://github.com/go-fast-docs/.github/tree/main/brand); the orange is the colour of the disc alone.

A merge to `main` that changes the site publishes it (`.github/workflows/site.yml`).
