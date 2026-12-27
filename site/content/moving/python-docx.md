---
title: From python-docx and openpyxl
weight: 2
description: Read Word documents and Excel workbooks with go-fast in place of python-docx or openpyxl.
---

## A Word document

With python-docx:

```python
from docx import Document

doc = Document("report.docx")
for p in doc.paragraphs:
    print(p.style.name, p.text)
for table in doc.tables:
    print([[cell.text for cell in row.cells] for row in table.rows])
```

With go-fast:

```python {run=true}
import gofast

doc = gofast.extract("report.docx")
for block in doc["parts"][0]["blocks"]:
    if "table" in block:
        print(block["table"]["rows"])
    else:
        print(block["kind"], block.get("marker", ""), block.get("text", "")[:60])
```

```text {output=true filename="Output"}
heading  Annual report 2025
heading  Visitors
paragraph  The library had 18,240 visitors in 2025, more than in any ye
footnote 1 Counted at the door; events in the courtyard are not include
[['Quarter', 'Adults', 'Children'], ['January to March', '2,710', '1,480'], ['April to June', '2,955', '1,690']]
image  Bar chart: visitors in 2023, 2024 and 2025
heading  Plans for 2026
list_item 1. Open on Sundays
list_item 2. Lend tools and musical instruments
paragraph  The reading room will be painted in April.
note  March
```

The two differ in more than names:

- **The order.** `doc.paragraphs` and `doc.tables` are two lists. go-fast gives paragraphs, tables and pictures in the order of the document.
- **The numbers of lists.** They are in `marker`, as Word shows them.
- **Everything else in the document:** footnotes, comments, text boxes, deleted text and pictures are blocks too.
- **Old files.** `.doc` files are read in the same way.

| python-docx | go-fast |
|---|---|
| `p.style.name == "Heading 1"` | `block["kind"] == "heading" and block["level"] == 1` |
| `run.bold`, `run.italic` | `spans=True`, then [`block["spans"]`](../../model/spans/) |
| `doc.core_properties.title` | `doc["metadata"].get("title")` |
| `doc.sections[0].header` | blocks of the kind `header` |

The names of styles are not given, but for the meaning they have: heading, quotation, code and the like.

## An Excel workbook

With openpyxl:

```python
from openpyxl import load_workbook

book = load_workbook("visitors.xlsx", data_only=True)
for sheet in book:
    for row in sheet.iter_rows(values_only=True):
        print(row)
```

With go-fast:

```python {run=true}
import gofast

book = gofast.extract("visitors.xlsx")
for sheet in book["parts"]:
    for block in sheet["blocks"]:
        if "table" in block:
            print(sheet["name"], block["loc"]["range"])
            for row in block["table"]["rows"]:
                print(row)
```

```text {output=true filename="Output"}
First quarter A1:C4
['Month', 'Visitors', 'Share of the year']
['2025-01-01', '1,410', '7.73026315789474%']
['2025-02-01', '1,322', '7.24780701754386%']
['2025-03-01', '1,458', '7.99342105263158%']
```

- **Cells are text**, with every stored digit: a date is `2025-01-01` and a share is `7.73026315789474%`. openpyxl gives Python numbers and dates. For the stored numbers, use `cells=True`: [Tables and cells](../../model/tables/) has an example.
- **Formulas and results come together.** openpyxl reads the file twice for that, with `data_only` and without.
- **`.xls` and `.xlsb` files** are read in the same way.

## What to keep the other tool for

Making documents and changing them, and reading the look of a document: fonts, colours, widths. go-fast does none of that.
