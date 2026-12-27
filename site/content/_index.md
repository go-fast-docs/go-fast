---
title: go-fast
layout: hextra-home
description: Turn PDF, Office, email, web and XML files, old formats included, into Markdown, HTML, JSON or text. One program, open source under the Apache License 2.0.
---

{{< banner >}}

{{< hextra/hero-headline >}}
One tool for every document
{{< /hextra/hero-headline >}}

{{< hextra/hero-subtitle >}}
go-fast makes preparing documents for AI, data sets, [knowledge bases](guides/knowledge-base/), archival preservation and [web publication](guides/web/) easy. It can convert PDF, Office, email, web and XML files into clean Markdown, HTML, JSON or text. go-fast handles all of today's most commonly used document formats as well as legacy file types all the way back to Word 6.
{{< /hextra/hero-subtitle >}}

{{< buttons >}}
{{< hextra/hero-button text="Get started" link="start/" >}}
{{< /buttons >}}

```sh
gofast -dir knowledge ~/documents                        # a folder to JSON, for a knowledge base
gofast -format markdown -images files -o page.md a.docx  # a document to Markdown, with its pictures
gofast -format html -o page.html report.pdf              # a PDF to a web page
```

You can use go-fast as a [command-line tool](start/command/) in the terminal, or as a library in your [Python](start/python/), [Node.js](start/nodejs/) and [Go](start/go/) projects.

Moving from pypdf, python-docx, markitdown, pandoc or a similar tool? Use our [migration guide](moving/) to get started.

## Supported file types {#file-types}

| | Read | Extensions |
|---|---|---|
| **PDF** | PDF, XPS, OpenXPS | `.pdf` `.xps` `.oxps` |
| **Word** | Word 2007 and later | `.docx` `.docm` `.dotx` `.dotm` |
| | Word 97 to 2003, Word 6 and 95 | `.doc` `.dot` |
| **Excel** | Excel 2007 and later | `.xlsx` `.xlsm` `.xlsb` `.xltx` `.xltm` |
| | Excel 97 to 2003, Excel 5 and 95 | `.xls` `.xlt` `.xla` |
| **PowerPoint** | PowerPoint 2007 and later | `.pptx` `.pptm` `.ppsx` `.ppsm` `.potx` `.potm` |
| | PowerPoint 97 to 2003 | `.ppt` `.pps` `.pot` |
| **Office as XML** | Word 2003 XML, Excel 2003 XML, Flat OPC | `.xml` |
| **Visio** | Visio 2013 and later | `.vsdx` `.vsdm` `.vstx` `.vstm` `.vssx` `.vssm` |
| **OpenDocument** | Text | `.odt` `.ott` `.fodt` `.odm` `.otm` `.oth` |
| | Spreadsheets | `.ods` `.ots` `.fods` |
| | Presentations | `.odp` `.otp` `.fodp` |
| | Drawings | `.odg` `.otg` `.fodg` |
| **Rich text** | RTF | `.rtf` |
| **Email** | Messages, mailboxes, Outlook | `.eml` `.mbox` `.mbx` `.msg` `winmail.dat` |
| | Calendars | `.ics` `.ifb` `.vcs` |
| | Contacts | `.vcf` `.vcard` |
| **Web** | Web pages | `.html` `.htm` `.xhtml` `.shtml` |
| | Web pages saved as one file | `.mht` `.mhtml` |
| **Books** | EPUB | `.epub` |
| **Markdown** | Markdown, Quarto, R Markdown, Cursor rules | `.md` `.markdown` `.mdown` `.mkd` `.mkdn` `.mdwn` `.qmd` `.rmd` `.mdc` |
| **Text** | Plain text | `.txt` `.text` |
| **Data** | Tables as text | `.csv` `.tsv` `.tab` |
| | JSON | `.json` `.jsonc` `.jsonl` `.ndjson` `.jsonlines` `.geojson` |
| | YAML | `.yaml` `.yml` |
| | Jupyter notebooks | `.ipynb` |
| **Subtitles** | SubRip, WebVTT | `.srt` `.vtt` `.webvtt` |
| **XML** | XML of any schema | `.xml` |
| | Technical documentation: DITA, DocBook, TEI | `.dita` `.ditamap` `.docbook` `.tei` |
| | News feeds | `.rss` `.atom` |
| | Translation: XLIFF, TMX, Trados, Phrase, memoQ | `.xlf` `.xliff` `.tmx` `.sdlxliff` `.mxliff` `.mqxliff` |
| **Archives** | The files in them, archives in archives too | `.zip` `.tar` `.tgz` `.gz` |

The [format pages](formats/) say what is read of each, what is not, and what can come out wrong. A file with another name, or none, is recognised by its content. Encrypted PDF, Office and OpenDocument files are read with their password.

**Not read:** go-fast has no text recognition (OCR), so a scanned page gives its picture, and its text only if the scan has a text layer. Images, audio, video, and Visio files older than 2013 are not read.

## Ready for production {#production}

{{< hextra/feature-grid cols="2" >}}
{{< hextra/feature-card title="Apache 2.0 licence" link="https://github.com/go-fast-docs/go-fast#licence" subtitle="The command, the packages and all nine libraries are licensed under the Apache License 2.0, a permissive open source licence. There are no dependencies other than the Go standard library." >}}
{{< hextra/feature-card title="Built for the cloud" link="guides/batches/" subtitle="One program of about 20 MB, with no service to run and nothing to install beside it. It fits a small container or a serverless function, on Linux, macOS and Windows, x86-64 and arm64." >}}
{{< hextra/feature-card title="Fast on large batches" link="https://github.com/go-fast-docs/go-fast/blob/main/docs/comparison.md" subtitle="Files are read in parallel on every processor. In our comparison with 26 other tools, 1,000 PDFs took 0.55 seconds on a 12-core desktop, and go-fast was the fastest or level on 13 of 15 formats." >}}
{{< hextra/feature-card title="One bad file never stops the rest" link="reference/warnings/" subtitle="A damaged file gives what can be read, with warnings that say what is missing. One that cannot be read is reported by name, and the next is read." >}}
{{< hextra/feature-card title="Safe with files from strangers" link="guides/untrusted/" subtitle="Macros and scripts are never run. Each file has a time limit, and limits on its size and on what it may decompress to." >}}
{{< hextra/feature-card title="Your data stays with you" subtitle="go-fast makes no network connection. There is no account, no key and no usage report: documents are read where they are." >}}
{{< /hextra/feature-grid >}}
