# go-fast

`gofast` reads documents of more than thirty kinds and gives them all in one form: headings, paragraphs, lists, tables, notes and pictures, each block traced to its source. It writes JSON, Markdown, HTML or text. It is one program with nothing to install beside it, and a Go package.

**Status: v0.19.0 (2026-12-27), on go-fast-core v0.19.0 (schema 0.5).** It pins go-fast-pdf v0.19.0, go-fast-ooxml v0.21.0, go-fast-msbin v0.21.0, go-fast-odf v0.18.0, go-fast-rtf v0.18.0, go-fast-html v0.21.0, go-fast-email v0.18.0 and go-fast-xml v0.23.0. What changed in each release is in [CHANGELOG.md](https://github.com/go-fast-docs/go-fast/blob/main/CHANGELOG.md), and what is not yet released in [`changelog.d`](https://github.com/go-fast-docs/go-fast/blob/main/changelog.d).

```sh
gofast report.pdf                              # JSON
gofast -format markdown -o notes.md notes.docx
gofast -dir out/ ~/documents/                  # a JSON file for each document, in a tree like the input's
gofast reports.zip > reports.jsonl             # each file in the archive is one line
```

## Install

| | |
|---|---|
| macOS | `brew install AOShei/tap/gofast` |
| Windows | `scoop bucket add aoshei https://github.com/AOShei/scoop-bucket`, then `scoop install aoshei/gofast` |
| Debian, Ubuntu, Fedora, RHEL | the `.deb` or `.rpm` of the [latest release](https://github.com/go-fast-docs/go-fast/releases) |
| Python 3.10 or later | `pip install go-fast-docs` |
| Node.js 22 or later | `npm install go-fast-docs` |
| Go 1.26 or later | `go install github.com/go-fast-docs/go-fast/cmd/gofast@latest` |

The releases page also has the program alone for Linux, macOS and Windows, on x86-64 and arm64. [Install](https://github.com/go-fast-docs/go-fast/blob/main/docs/install.md) says how to verify a download and what macOS asks.

## What it reads

| Files | Library |
|---|---|
| PDF, XPS, OpenXPS | [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf) |
| Word, Excel, PowerPoint and Visio, 2007 and later | [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml) |
| Word, Excel and PowerPoint 97 to 2003, Word 6 and 95, Excel 5 and 95 | [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin) |
| OpenDocument: text, spreadsheets, presentations, drawings | [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf) |
| RTF | [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf) |
| Mail (`.eml`, `.mbox`, `.msg`, `winmail.dat`), calendars, contacts | [go-fast-email](https://github.com/go-fast-docs/go-fast-email) |
| HTML, Markdown, text, EPUB, CSV, notebooks, JSON, YAML, saved web pages, subtitles | [go-fast-html](https://github.com/go-fast-docs/go-fast-html) |
| XML of any schema, 26 of them with a profile | [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml) |
| zip, tar, gzip | this module |

Attachments and embedded files are read too, whatever their format, and come inside the document that holds them. [What is read](https://github.com/go-fast-docs/go-fast/blob/main/docs/formats.md) lists every extension and says how a format is told.

## The options used most

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE`, `-dir DIR` | write to a file, or one file for each document |
| `-j N` | files read at once (one for each CPU by default) |
| `-images files` | save the pictures to files that the output links to; `data` puts them in the JSON, `none` leaves them out |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-exclude-display` | leave out what the file declares hidden or drawn with no ink |
| `-loc-markers` | a line before each block with its place, for citations in Markdown and text |
| `-password-env NAME` | the password of encrypted files, from an environment variable |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofast -h` lists every option, and [The command](https://github.com/go-fast-docs/go-fast/blob/main/docs/command.md) explains them.

## From a program

Go:

```go
e := &gofast.Extractor{}
doc, err := e.Extract(ctx, r, size, &gofastcore.Options{Name: "report.pdf"})
```

Python:

```python
import gofast

doc = gofast.extract("report.pdf")             # the JSON model, as a dict
md = gofast.extract("notes.docx", format="markdown")
```

Node.js:

```js
import { extract } from 'go-fast-docs';

const doc = await extract('report.pdf');       // the JSON model, as an object
```

More: [the Go package](https://github.com/go-fast-docs/go-fast/blob/main/docs/library.md), [Python](https://github.com/go-fast-docs/go-fast/blob/main/python/README.md), [Node.js](https://github.com/go-fast-docs/go-fast/blob/main/npm/go-fast-docs/README.md). [go-fast-core](https://github.com/go-fast-docs/go-fast-core) describes the document.

## What to know first

- **Everything the file holds is given.** What the file declares not shown carries `display`, and can be left out. Nothing is judged from how it looks.
- **Damage is a warning, not an error.** What can be read is returned, and `warnings` say what could not. A file that cannot be read at all is named on standard error, and the exit status is 1.
- **Text is never cut into pieces by size.** Splitting for a search index is left to you; every block is traced to its source, for the citation.
- **Nothing is run and nothing is fetched**, and there is no OCR: a scan with no text layer gives pictures.
- **What a file may cost is bounded**, archives included. The defaults suit your own files; for files from strangers read [SECURITY.md](https://github.com/go-fast-docs/go-fast/blob/main/SECURITY.md).

## Beside other tools

Over 8,900 files from Common Crawl that nobody had opened before, 26 other tools were measured with the same rules. go-fast was the fastest, or level with the fastest, on thirteen of the fifteen formats with 24 workers; Kreuzberg is faster on `.ppt` and lxml on XML. It found the most words on ten of the twelve formats that could be scored; it is behind on PDF, by 0.1 percentage points, and on XML, by 0.5. [The comparison](https://github.com/go-fast-docs/go-fast/blob/main/docs/comparison.md) has the table, the rules, and every place where go-fast is behind.

## Documentation

**[go-fast-docs.github.io/go-fast](https://go-fast-docs.github.io/go-fast/)** has the guide for users: getting started with the command, Python, Node.js and Go, and the document model with an example of each field. In this repository:

- [Install](https://github.com/go-fast-docs/go-fast/blob/main/docs/install.md)
- [What is read, and by which library](https://github.com/go-fast-docs/go-fast/blob/main/docs/formats.md)
- [Archives](https://github.com/go-fast-docs/go-fast/blob/main/docs/archives.md): what becomes of members, names and damage
- [The command](https://github.com/go-fast-docs/go-fast/blob/main/docs/command.md)
- [The package](https://github.com/go-fast-docs/go-fast/blob/main/docs/library.md)
- [Beside other tools](https://github.com/go-fast-docs/go-fast/blob/main/docs/comparison.md)
- [Before a release](https://github.com/go-fast-docs/go-fast/blob/main/docs/development.md)

## Licence

Apache License 2.0, see [LICENSE](https://github.com/go-fast-docs/go-fast/blob/main/LICENSE), with the credits to keep in [NOTICE](https://github.com/go-fast-docs/go-fast/blob/main/NOTICE). Releases up to v0.18.0 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for. If your app or company uses go-fast, you are welcome to show it: [the badge and the logo](https://github.com/go-fast-docs/go-fast/tree/main/brand) are ready to copy.
