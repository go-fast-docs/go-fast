---
title: From pypdf and pdfplumber
weight: 1
description: Read the text, tables and metadata of PDF files with go-fast in place of pypdf or pdfplumber.
---

## The text of the pages

With pypdf:

```python
from pypdf import PdfReader

reader = PdfReader("report.pdf")
for page in reader.pages:
    print(page.extract_text())
```

With go-fast:

```python {run=true}
import gofast

doc = gofast.extract("report.pdf")
for page in doc["parts"]:
    print("--- page", page["number"])
    for block in page["blocks"]:
        print(block["kind"] + ":", block.get("text", "")[:50])
```

```text {output=true filename="Output"}
--- page 1
heading: Annual report 2025
heading: Visitors
paragraph: The library had 18,240 visitors in 2025, more than
table: 
--- page 2
heading: Plans for 2026
paragraph: The library will open on Sundays from March, and w
```

pypdf gives the lines of the page. go-fast gives paragraphs, joined over the ends of lines, and says which are headings, tables, and headers of pages. For the plain text alone, add `format="text"`.

## Tables

With pdfplumber:

```python
import pdfplumber

with pdfplumber.open("report.pdf") as pdf:
    for page in pdf.pages:
        for table in page.extract_tables():
            print(table)
```

With go-fast:

```python {run=true}
import gofast

for page in gofast.extract("report.pdf")["parts"]:
    for block in page["blocks"]:
        if "table" in block:
            print(block["table"]["rows"])
```

```text {output=true filename="Output"}
[['Quarter', 'Adults', 'Children'], ['January to March', '2,710', '1,480'], ['April to June', '2,955', '1,690'], ['July to September', '2,480', '1,935']]
```

## One for the other

| pypdf, pdfplumber | go-fast |
|---|---|
| `len(reader.pages)` | `len(doc["parts"])` |
| `reader.metadata` | `doc["metadata"]` |
| `reader.outline` | `doc.get("outline")` |
| `reader.attachments` | `doc.get("children")`, already read |
| `page.images` | `images="data"` or `images_dir="pictures"` |
| `reader.decrypt("...")` | `password="..."` |
| `page.extract_words()` | the box of each block, in `loc.bbox` |

## What you gain

- The same program reads Word, Excel, mail and the other formats.
- Damaged files and scanned pages say so, in [warnings](../../reference/warnings/).
- A block has its box, for a citation.

## What to keep the other tool for

- **Changing PDF files**: joining, splitting, turning pages, filling forms. That is what pypdf does, and go-fast does not.
- **The place of every word or line.** The command gives the box of blocks. In Go, [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf/blob/main/docs/library.md) also gives that of each word.
- **Settings for finding tables.** pdfplumber lets you tune them for one kind of page, and go-fast has none.
