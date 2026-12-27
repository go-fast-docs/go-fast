---
title: Getting started
weight: 1
cascade:
  type: docs
description: Install gofast and read a first document.
---

go-fast reads a document and gives its content in a form that is the same for every kind of file. You can use it in four ways, which read the same files and give the same results:

{{< cards >}}
{{< card link="command/" title="The command" subtitle="Convert files, folders and archives in a terminal or a script." >}}
{{< card link="python/" title="Python" subtitle="Documents as dictionaries, or as Markdown." >}}
{{< card link="nodejs/" title="Node.js" subtitle="Documents as objects, with types for TypeScript." >}}
{{< card link="go/" title="Go" subtitle="The libraries themselves, inside your program." >}}
{{< /cards >}}

[Install](install/) comes first. It takes one line on most systems. If you use pypdf, python-docx, markitdown or pandoc now, [Moving from other tools](../moving/) shows the same work in both.

## Which format to ask for

| Format | Choose it when |
|---|---|
| `json`, the default | a program works with the content: search, citations, tables as data. It holds everything that was read, and [the document model](../model/) describes it |
| `markdown` | a language model or a person reads it. Headings, lists, tables and links are kept |
| `html` | a browser shows it |
| `text` | only the words matter |

## The sample files

The examples on this site read five small files. Download them to follow along:
[report.docx](../samples/report.docx), [report.pdf](../samples/report.pdf), [visitors.xlsx](../samples/visitors.xlsx), [message.eml](../samples/message.eml) and [notice.html](../samples/notice.html).

Each output you see was made by the program shown above it, and is checked again with every change of go-fast.
