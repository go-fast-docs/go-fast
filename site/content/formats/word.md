---
title: Word
weight: 2
description: What is read of Word documents, from Word 6 to today.
---

**Files:** `.docx`, `.docm`, `.dotx`, `.dotm`; `.doc` and `.dot` of Word 97 to 2003 and of Word 6 and 95; documents saved as XML by Word 2003 or later. A document is one part of the kind `body`.

## What is read

| Content | How it comes out |
|---|---|
| Headings and lists | From the styles, with the numbers that Word shows. |
| Tables | With merged cells, and tables in cells. |
| Tracked changes | The text as if all were accepted, and each deletion as a note with its author and date. |
| Comments, footnotes, endnotes | Where they belong, with authors and dates. |
| Text boxes, WordArt, headers and footers | Yes. |
| Equations | Blocks of the kind `formula`. |
| Charts | Their data, as a table. |
| Pictures and embedded files | Yes, each where it stands. |
| Fields, such as a table of contents | The text that Word stored. |
| Macros | Their code, as [stored content](../../model/hidden/). They are never run. |

Hidden text is given, and [marked as hidden](../../model/hidden/).

## What is not read

- **Page numbers.** A Word document has no pages until a program lays it out. If Word recorded where its pages ended, `loc.page` has the number.
- **Files under rights management**, and Word 2 and older.
- **Text of earlier saves** that a `.doc` file can still hold.
- **In Word 6 and 95:** equations, and the code of macros.

## What can come out wrong

- **A heading that is only large, bold text** is a paragraph, because the document does not say that it is a heading.
- **A field that was not updated** has its old text, as in Word.
- **List numbers in Word 6 and 95** are counted, because the file does not hold them. A paragraph for which the rule is not known has no number, and a warning says so.

## In detail

[Word documents](https://github.com/go-fast-docs/go-fast-ooxml/blob/main/docs/word.md) in [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml), and [Word 97 to 2003](https://github.com/go-fast-docs/go-fast-msbin/blob/main/docs/word.md) in [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin).
