---
title: PDF and XPS
weight: 1
description: What is read of PDF, XPS and OpenXPS files, and what can come out wrong.
---

**Files:** `.pdf`, `.xps`, `.oxps`. Each page is a part, and each block has its box on the page.

## What is read

| Content | How it comes out |
|---|---|
| Text | Paragraphs in reading order, also in columns, and across a page break. |
| Headings | From the tags or the outline of the file, or else from the size and weight of the type. |
| Lists and tables | From the tags, or else from the markers, the lines and the columns. |
| Headers, footers and page numbers | Blocks of the kinds `header` and `footer`. |
| Footnotes | Blocks of the kind `footnote`, with their marks. |
| Pictures | A block for each, with its description if the file has one. |
| Form fields, comments, attached files, metadata, outline | Yes. |
| Text under a scan | As the scanner wrote it. |

A PDF file mostly holds letters at places, and not paragraphs. Only a tagged file says what is a heading or a table. A block that go-fast worked out from the page has `"origin": "inferred"`.

Encrypted files are read [with a password or a key](../../guides/encrypted/). If the index of a file is damaged, go-fast builds it again. If a page cannot be read, the others are.

## What is not read

- **Scans without text.** The page has the warning `part.image_only`: see [Pictures and scans](../../guides/scans/).
- **Sound, video, 3D models**, and forms of the kind "dynamic XFA". They are counted in a warning.
- **Letters that the font does not name.** They are `U+FFFD`, with the warning `text.unmapped_glyphs`.

## What can come out wrong

- **A table without lines and with narrow gaps** between its columns can come out as paragraphs. go-fast prefers that to a table that is none.
- **A heading that looks like the text around it** is a paragraph, if the file has no tags.
- **Two columns with a very narrow gap** can be read as one line.
- **Paragraphs with double spacing**, on a page with single spacing, can be cut in two.
- **Colours of pictures for print** (CMYK) are near, and not exact.

## In detail

[What is read](https://github.com/go-fast-docs/go-fast-pdf/blob/main/docs/reading.md), [Limitations](https://github.com/go-fast-docs/go-fast-pdf/blob/main/docs/limitations.md), [Pictures](https://github.com/go-fast-docs/go-fast-pdf/blob/main/docs/images.md), [XPS](https://github.com/go-fast-docs/go-fast-pdf/blob/main/docs/xps.md), in the library [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf).
