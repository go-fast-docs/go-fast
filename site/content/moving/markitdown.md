---
title: From markitdown
weight: 3
description: Convert documents to Markdown with go-fast in place of markitdown.
---

With markitdown:

```python
from markitdown import MarkItDown

print(MarkItDown().convert("report.docx").text_content)
```

With go-fast:

```python {run=true}
import gofast

print(gofast.extract("report.docx", format="markdown"))
```

```markdown {output=true filename="Output"}
# Annual report 2025

# Visitors

The library had **18,240 visitors** in 2025, more than in any year before. The figures are on [our website](<https://library.example/figures>).

\[^1]: Counted at the door; events in the courtyard are not included.

| Quarter | Adults | Children |
| --- | --- | --- |
| January to March | 2,710 | 1,480 |
| April to June | 2,955 | 1,690 |

<!-- image -->
Bar chart: visitors in 2023, 2024 and 2025

# Plans for 2026

1. Open on Sundays
2. Lend tools and musical instruments

The reading room will be painted in April.

~~March~~
```

On the command line, `markitdown report.docx > report.md` becomes:

```sh {run=true}
gofast -format markdown -o report.md report.docx
```

For many files, use one run in place of a loop: `gofast -format markdown -dir out folder`. See [Documents for the web](../../guides/web/).

## What differs

| | go-fast |
|---|---|
| Structure | [JSON](../../model/) with each heading, table and its place, as well as Markdown. |
| Citations | `-loc-markers` writes the page or cells of each block into the Markdown. |
| PDF | Headings, lists and tables. The headers and footers of pages are left out. |
| Old formats | `.doc`, `.ppt`, OpenDocument and RTF are read too. |
| Numbers of a workbook | As text with every stored digit; `-rounded` gives them as shown. |
| Attachments of mail | Read with the message. |
| Installation | One program without other packages. |

## What to keep markitdown for

- **Pictures and sound.** With other services, markitdown can describe pictures and write down speech. go-fast gives you the [pictures](../../guides/scans/), and you choose the model.
- **Addresses on the web**, such as a YouTube page. go-fast makes no network connection: download the page first.
- **Links to footnotes.** In a Word document, markitdown writes a link from the text to the footnote. go-fast puts the footnote after its paragraph, without a link.
- **Plug-ins** in Python.
