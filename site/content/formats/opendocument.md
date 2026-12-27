---
title: OpenDocument and RTF
weight: 5
description: What is read of LibreOffice and OpenOffice documents, and of RTF files.
---

**Files:** text `.odt`, `.ott`, `.fodt`, `.odm`, `.otm`, `.oth`; spreadsheets `.ods`, `.ots`, `.fods`; presentations `.odp`, `.otp`, `.fodp`; drawings `.odg`, `.otg`, `.fodg`; Rich Text Format `.rtf`.

## What is read

These files come out as those of [Word](../word/), [Excel](../excel/) and [PowerPoint](../powerpoint/) do, with the same blocks for the same content: headings, numbered lists, tables, tracked changes, comments, notes, pictures and embedded files. Encrypted OpenDocument files are read with their password.

An RTF file that Outlook made from a web page gives the web page.

## What is not read

- **OpenDocument:** charts, formulas, images and databases that were saved as documents of their own, and the formats of OpenOffice.org 1.
- **RTF:** equations, and drawings other than text boxes and pictures.
- **RTF:** the numbers of lists that Word 6 and 95 wrote without their text.

## What can come out wrong

- **A heading that is only large, bold text** is a paragraph, as in Word.
- **RTF with unusual symbol fonts:** go-fast knows Symbol, Wingdings and Webdings. Signs of others can be `U+FFFD`, with the warning `text.unmapped_glyphs`.

## In detail

[Text documents](https://github.com/go-fast-docs/go-fast-odf/blob/main/docs/text-documents.md), [spreadsheets](https://github.com/go-fast-docs/go-fast-odf/blob/main/docs/spreadsheets.md) and [presentations and drawings](https://github.com/go-fast-docs/go-fast-odf/blob/main/docs/presentations.md) in [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf), and [RTF](https://github.com/go-fast-docs/go-fast-rtf/blob/main/docs/mapping.md) in [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf).
