---
title: PowerPoint and Visio
weight: 4
description: What is read of presentations and Visio drawings.
---

**Files:** `.pptx`, `.pptm`, `.ppsx`, `.ppsm`, `.potx`, `.potm`; `.ppt`, `.pps` and `.pot` of PowerPoint 97 to 2003; Visio `.vsdx`, `.vsdm`, `.vstx`, `.vstm`, `.vssx`, `.vssm`. Each slide or page is a part, and each block has its box on it.

## What is read

| Content | How it comes out |
|---|---|
| Titles | Headings. |
| Text of all shapes | In reading order, with lists and their levels. |
| Tables, charts, SmartArt | Tables as tables, charts as the table of their data, and SmartArt as its text. |
| Speaker's notes and comments | Notes, after the slide. |
| Hidden slides | Given, and [marked as hidden](../../model/hidden/). |
| Pictures and embedded files | Yes. |
| Visio: text and data of shapes, comments | Yes. |

## What is not read

- **Sound and video.** They are counted in a warning.
- **The lines between shapes of a Visio drawing.** The text of the shapes is there, and not which shape leads to which.
- **PowerPoint 95 and older, and Visio before 2013** (`.vsd`, `.vdx`).

## What can come out wrong

- **The order of text boxes** on a slide is worked out from their places. On a slide with a free layout, it can differ from what the author meant.
- **A title that is not in the title box** of the slide is a paragraph.

## In detail

[Presentations](https://github.com/go-fast-docs/go-fast-ooxml/blob/main/docs/powerpoint.md) and [Visio drawings](https://github.com/go-fast-docs/go-fast-ooxml/blob/main/docs/visio.md) in [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml), and [PowerPoint 97 to 2003](https://github.com/go-fast-docs/go-fast-msbin/blob/main/docs/presentations.md) in [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin).
