---
title: Web pages, e-books and text
weight: 7
description: What is read of HTML, EPUB, Markdown, plain text and subtitles.
---

**Files:** web pages `.html`, `.htm`, `.xhtml`, `.shtml`; pages saved as one file `.mht`, `.mhtml`; e-books `.epub`; Markdown `.md`, `.markdown`, `.mdown`, `.mkd`, `.mkdn`, `.mdwn`, `.qmd`, `.rmd`, `.mdc`; plain text `.txt`, `.text`; subtitles `.srt`, `.vtt`, `.webvtt`.

## What is read

| Content | How it comes out |
|---|---|
| The whole page | All its text, also menus and footers. |
| Headings, lists, tables, quotations, code | As the page marks them. |
| Text that the page hides | Given, and [marked as hidden](../../model/hidden/). |
| Alternative texts and labels | Notes, at their places. |
| Links and pictures | Yes. Pictures inside the file are given, and others are named and not fetched. |
| Metadata, front matter of Markdown | In the metadata. |
| E-books | A part for each chapter, with the table of contents in `outline`. |
| Subtitles | A block for each, with its start and end. |

## What is not read

- **What a script would write.** go-fast runs no scripts. A page that is empty without them is empty here: save it from a browser first.
- **What style sheets say.** Text that only a style sheet hides is given as visible text.
- **Encrypted chapters** of e-books (DRM).

## What can come out wrong

- **Menus and advertisements** stand among the text. go-fast does not judge what the main text is.
- **Tables that are used for layout** come out as tables.
- **Plain text** has paragraphs only. Nothing in it says what is a heading.
- **Old pages that do not say their character set** are read in the set their bytes show, with the warning `text.encoding_detected`. Where none is certain, the file is refused; `-charset` gives the set to use.

## In detail

[Web pages](https://github.com/go-fast-docs/go-fast-html/blob/main/docs/html.md), [E-books and saved pages](https://github.com/go-fast-docs/go-fast-html/blob/main/docs/epub.md), [Markdown and text](https://github.com/go-fast-docs/go-fast-html/blob/main/docs/markdown.md), [Subtitles](https://github.com/go-fast-docs/go-fast-html/blob/main/docs/subtitles.md), in the library [go-fast-html](https://github.com/go-fast-docs/go-fast-html).
