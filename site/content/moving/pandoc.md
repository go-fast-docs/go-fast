---
title: From pandoc
weight: 4
description: When to read documents with go-fast in place of pandoc, and when to use both.
---

pandoc converts between many formats, in both directions. go-fast reads more kinds of office files and PDF, and writes Markdown, HTML, text and JSON. Many people will want both.

| pandoc | go-fast |
|---|---|
| `pandoc report.docx -t gfm -o report.md` | `gofast -format markdown -o report.md report.docx` |
| `pandoc report.docx -s -o report.html` | `gofast -format html -o report.html report.docx` |
| `pandoc report.docx -o report.html` | `gofast -format html -fragment -o report.html report.docx` |
| `pandoc report.docx -t plain` | `gofast -format text report.docx` |
| `pandoc report.docx -t json` | `gofast report.docx`, in [another form](../../model/) |
| `--extract-media=DIR` | `-images-dir DIR` |
| `--track-changes=accept` | the default, and deleted text is given as a note |

## Give a PDF or an old Word file to pandoc

pandoc does not read PDF, `.doc`, `.xls` or `.ppt` files. go-fast can read them, and pandoc can write what you need:

```sh
gofast -format html -images files -o report.html report.pdf
pandoc report.html -o report.docx
```

## What differs

- **PDF, Office 97 to 2003, mail, Visio and archives** are read by go-fast alone.
- **Nothing is dropped in silence.** Comments, hidden text and text boxes are in the JSON, and what cannot be read has a [warning](../../reference/warnings/).
- **Many files** are read in one run, on all processors.
- **The licence.** go-fast is licensed under the Apache License 2.0, a permissive licence. pandoc is licensed under the GPL, a copyleft licence.

## What to keep pandoc for

- **Writing** Word, PowerPoint, LaTeX, EPUB, PDF and others.
- **Reading** LaTeX, reStructuredText, Org, wiki markup and other languages for text.
- **Templates, filters and bibliographies.**
