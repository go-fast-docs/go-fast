---
title: Data from tables
weight: 3
description: Take tables out of workbooks, PDF files and documents as rows, with exact numbers.
---

A table has the same form whatever file it is in: `rows`, a list of lists of text. So one program reads the tables of a workbook, a PDF file, a Word document and a web page.

## Every table to CSV

```python {run=true}
import csv, gofast

for result in gofast.extract_many(["visitors.xlsx", "report.pdf", "report.docx"]):
    count = 0
    for part in result.document["parts"]:
        for block in part.get("blocks", []):
            if "table" in block:
                count += 1
                name = f"{result.path}-{count}.csv"
                with open(name, "w", newline="", encoding="utf-8") as f:
                    csv.writer(f).writerows(block["table"]["rows"])
                print(name, len(block["table"]["rows"]), "rows")
```

```text {output=true filename="Output"}
visitors.xlsx-1.csv 4 rows
report.pdf-1.csv 4 rows
report.docx-1.csv 3 rows
```

```sh {run=true}
cat report.pdf-1.csv
```

```text {output=true filename="Output"}
Quarter,Adults,Children
January to March,"2,710","1,480"
April to June,"2,955","1,690"
July to September,"2,480","1,935"
```

## Exact or rounded numbers

A workbook stores more digits than it shows. go-fast gives the stored value; `-rounded` gives what the sheet shows:

```sh {run=true}
gofast visitors.xlsx | jq -c '.parts[0].blocks[0].table.rows[1]'
gofast -rounded visitors.xlsx | jq -c '.parts[0].blocks[0].table.rows[1]'
```

```json {output=true filename="Output"}
["2025-01-01","1,410","7.73026315789474%"]
["2025-01-01","1,410","7.73%"]
```

Use the stored value to calculate, and the rounded one to show the table as its author saw it.

## Formulas and types

With `-cells`, each cell also has its type, its stored value and its formula, in `cells`. [Tables and cells](../../model/tables/) explains the fields.

```sh {run=true}
gofast -cells visitors.xlsx | jq -c '.parts[0].blocks[0].table.cells[0:2]'
```

```json {output=true filename="Output"}
[{"row":1,"col":0,"type":"date","value":"45658"},{"row":1,"col":1,"type":"number","value":"1410"}]
```

go-fast does not calculate. A formula has the result that the program that saved the file stored. If the file has none, the cell is empty and the warning `table.formula_no_value` says so.

## Tables in PDF files

Most PDF files do not say where a table is. go-fast tells it from the lines and the columns, and the block then has `"origin": "inferred"`. It takes a doubtful table as text instead of giving you a wrong one, so check the result where every table matters:

- A table that runs over several pages is a block on each page. If the file is tagged, as those saved from Word often are, the later blocks have `continued`. In other files each page has a table of its own.
- A table that is a picture, as in a scan, is not read as a table.
