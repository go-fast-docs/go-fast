---
title: Excel
weight: 3
description: What is read of Excel workbooks, from Excel 5 to today.
---

**Files:** `.xlsx`, `.xlsm`, `.xlsb`, `.xltx`, `.xltm`; `.xls`, `.xlt` and `.xla` of Excel 97 to 2003 and of Excel 5 and 95; Excel 2003 XML. Each sheet is a part, and each block has its range of cells.

## What is read

| Content | How it comes out |
|---|---|
| Cells | A table for each filled area of the sheet. |
| Numbers | With every digit that is stored. `-rounded` gives them as the sheet shows them. |
| Dates | In the form `2025-01-31`. |
| Formulas, types and stored values | With `-cells`. |
| Hidden sheets, rows and columns | Given, and [marked as hidden](../../model/hidden/). |
| Charts | Their data, as a table. |
| Comments, text boxes, drop-down lists, names, pivot tables | Yes. |
| Pictures and embedded files | Yes, with the cells they stand at. |
| Macros | Their code, as stored content. They are never run. |

## What is not read

- **Results that the file does not have.** go-fast does not calculate. The cell is empty, with the warning `table.formula_no_value`.
- **Data of other files** that a formula refers to. Only the values stored in the workbook are given.
- **Colours**, which can mean something to a person. go-fast does not give them.
- **Dialog sheets**, and Excel 4 and older.

## What can come out wrong

- **A title above a table** is often a row of the table, because a sheet does not say what is a title.
- **Tables that the workbook does not declare** are worked out from the empty rows and columns between them, and have `"origin": "inferred"`. Those made with "Format as Table" are declared, and have their header row.
- **A sheet with scattered cells** gives many small tables.

## In detail

[Excel workbooks](https://github.com/go-fast-docs/go-fast-ooxml/blob/main/docs/excel.md) in [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml), and [Excel 97 to 2003](https://github.com/go-fast-docs/go-fast-msbin/blob/main/docs/workbooks.md) in [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin).
