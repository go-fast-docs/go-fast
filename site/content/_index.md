---
title: go-fast
layout: hextra-home
description: Read documents of more than thirty kinds into one form, each block traced to its source.
---

{{< banner >}}

{{< hextra/hero-headline >}}
Every document in one form
{{< /hextra/hero-headline >}}

{{< hextra/hero-subtitle >}}
go-fast reads PDF, Office, mail, web pages, XML and other files, more than thirty kinds in all. It gives headings, paragraphs, lists, tables, notes and pictures, each block traced to its source, as JSON, Markdown, HTML or text.
{{< /hextra/hero-subtitle >}}

{{< hextra/hero-button text="Get started" link="start/" >}}

```sh
gofast -format markdown report.pdf              # one file
gofast -dir converted ~/documents               # a folder, with a JSON file for each document
gofast -format markdown -o mail.md message.eml  # a message, with its attachments
```

{{< hextra/feature-grid >}}
{{< hextra/feature-card title="One program" subtitle="Nothing to install beside it. A command, a Python package, a Node.js package and a Go module, for Linux, macOS and Windows." >}}
{{< hextra/feature-card title="Every block can be cited" subtitle="A box on the page, a range of cells, the bytes in the file: an answer built from a document can show where it was read." >}}
{{< hextra/feature-card title="Nothing is lost in silence" subtitle="What could not be read is a warning with a code. What the file declares hidden is given, and marked." >}}
{{< hextra/feature-card title="Made for large batches" subtitle="Folders and archives are read with all processors, in order. One damaged file never stops the others." >}}
{{< hextra/feature-card title="Safe with files from strangers" subtitle="Nothing is run and nothing is fetched. Time, memory and output of every file are bounded." >}}
{{< hextra/feature-card title="Open source" subtitle="The MIT licence, for every library of the series. No service, no account, no data leaves your machine." >}}
{{< /hextra/feature-grid >}}
