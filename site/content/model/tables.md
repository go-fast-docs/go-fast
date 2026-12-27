---
title: Tables and cells
weight: 3
description: How a table is given, from merged cells to the formulas of a spreadsheet.
---

A table is a grid of texts. Every row has the same number of cells:

```json {filename="report.docx: parts[0].blocks[4].table"}
{
  "header_rows": 1,
  "rows": [
    ["Quarter", "Adults", "Children"],
    ["January to March", "2,710", "1,480"],
    ["April to June", "2,955", "1,690"]
  ],
  "row_locs": [
    {"offset": 1226, "length": 266},
    {"offset": 1492, "length": 240},
    {"offset": 1732, "length": 237}
  ]
}
```

A table is one block, however large it is. It is never split. A sheet with several separate areas gives a table for each.

## Fields of a table

| Field | Type | Meaning |
|---|---|---|
| `header_rows` | number | How many rows at the top are headers. Left out if none is known to be. |
| `rows` | array of arrays of strings | The texts of the cells. Always there. |
| `merges` | array | [Merged cells](#merged-cells). |
| `display` | array | [Hidden](../hidden/) rows, columns or cells: `row`, `col`, `row_span`, `col_span` and the reason in `display`. |
| `cells` | array | What cells hold [besides their text](#formulas-values-and-links). |
| `row_locs` | array | The [place](../places/) of each row, one for each entry of `rows`. |
| `col_locs` | array | For the data of a chart: the cells that each column was taken from. |

## Merged cells

The text of a merged cell stands in its top left cell. The other cells that it covers are empty. Rows and columns are counted from 0:

| Field | Type | Meaning |
|---|---|---|
| `row`, `col` | number | The top left cell. |
| `row_span`, `col_span` | number | How many rows and columns it covers. |

## Numbers and dates

A cell has its number in the format of the spreadsheet, with every digit that is stored:

```json {filename="visitors.xlsx: parts[0].blocks[0].table.rows"}
[
  ["Month", "Visitors", "Share of the year"],
  ["2025-01-01", "1,410", "7.73026315789474%"],
  ["2025-02-01", "1,322", "7.24780701754386%"],
  ["2025-03-01", "1,458", "7.99342105263158%"]
]
```

The spreadsheet shows `7.73%` in the last column. go-fast gives all the digits, because a rounded number cannot be made exact again. To get the numbers as they are shown, use `-rounded`:

```json {filename="visitors.xlsx: parts[0].blocks[0].table.rows" args="-rounded"}
[
  ["Month", "Visitors", "Share of the year"],
  ["2025-01-01", "1,410", "7.73%"],
  ["2025-02-01", "1,322", "7.25%"],
  ["2025-03-01", "1,458", "7.99%"]
]
```

**Dates are always written as year, month, day**, such as `2025-01-01`, whatever the format of the cell. `03/04/2026` is a day in March in one country and in April in another.

## Formulas, values and links

`-cells` adds what the cells of a spreadsheet hold besides the text. Only cells that have something more are listed:

```json {filename="visitors.xlsx: parts[0].blocks[0].table.cells" args="-cells"}
[
  {"row": 1, "col": 0, "type": "date", "value": "45658"},
  {"row": 1, "col": 1, "type": "number", "value": "1410"},
  {
    "row": 1,
    "col": 2,
    "formula": "B2/18240",
    "type": "number",
    "value": "0.07730263157894737"
  },
  {"row": 2, "col": 0, "type": "date", "value": "45689"},
  {"row": 2, "col": 1, "type": "number", "value": "1322"},
  {
    "row": 2,
    "col": 2,
    "formula": "B3/18240",
    "type": "number",
    "value": "0.07247807017543859"
  },
  {"row": 3, "col": 0, "type": "date", "value": "45717"},
  {"row": 3, "col": 1, "type": "number", "value": "1458"},
  {
    "row": 3,
    "col": 2,
    "formula": "B4/18240",
    "type": "number",
    "value": "0.07993421052631579"
  }
]
```

| Field | Type | Meaning |
|---|---|---|
| `row`, `col` | number | The cell, counted from 0. |
| `formula` | string | The formula, without the `=`. It is not calculated: the text of the cell is the result that the file holds. |
| `type` | string | What is stored: `number`, `date`, `bool`, `error` or `text`. |
| `value` | string | What is stored, where the text does not have it in full: the number behind a percentage, or behind a date. |
| `href` | string | Where the cell links to. This comes with `-spans`. |

## Charts

A chart gives a `caption` with its title and a `table` with its data. The table has `"role": "chart"` in `attrs`, and the kind of chart in `attrs.chart`. A pivot table has `"role": "pivot"`.
