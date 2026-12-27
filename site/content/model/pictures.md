---
title: Pictures
weight: 4
description: What is said of a picture, how to get its bytes, and what a crop means.
---

A picture is a block of the kind `image`, at its place among the text. Its `text` is the description that the author gave it, if there is one:

```json {filename="report.docx: parts[0].blocks[5]"}
{
  "kind": "image",
  "text": "Bar chart: visitors in 2023, 2024 and 2025",
  "image": {
    "id": "word/media/chart.png",
    "mime": "image/png",
    "width": 120,
    "height": 80
  },
  "loc": {"offset": 2028, "length": 479}
}
```

There is no text recognition: go-fast does not say what a picture shows. A page that is only a scan gives a picture and the [warning](../warnings/) `part.image_only`, so you know which pages to send to a program for text recognition.

## Get the pictures

`-images` decides what is given:

| Value | What you get |
|---|---|
| `meta`, the default | A block for each picture, without its bytes. |
| `files` | The pictures are saved to a folder, and Markdown, HTML and JSON link to them. |
| `data` | The bytes are in the JSON, as base64. |
| `none` | No blocks for pictures. A description is kept as a note. |

```sh {run=true}
gofast -format markdown -images files -o report.md report.docx
grep -A 1 '!\[' report.md
```

```markdown {output=true filename="Output"}
![Bar chart: visitors in 2023, 2024 and 2025](report.images/f2fe2586216c6246162e585fab035bc4.png)
```

The name of a saved picture is made from its bytes. A logo that is on every page is saved once.

## Fields of a picture

| Field | Type | Meaning |
|---|---|---|
| `id` | string | The picture in the file. Two blocks with the same `id` show the same picture. |
| `mime` | string | Its type, such as `image/png`. |
| `src` | string | Where it can be opened: the file it was saved to, or its address on the web. |
| `width`, `height` | number | Its size in pixels. |
| `crop` | object | What the document cuts off: [Crop](#crop). |
| `data` | string | With `-images data`: the bytes, as base64. A picture that is used several times has them the first time. |
| `href` | string | Where a click on the picture leads. |

A picture that the document shows turned or mirrored is given turned or mirrored. Its `id` then ends with the position, such as `-r90`.

## Crop

A document can show a part of a picture and still hold all of it. go-fast gives the whole picture, and `crop` says what is cut off:

| Field | Type | Meaning |
|---|---|---|
| `left`, `top`, `right`, `bottom` | number | How much is cut at each side, from 0 to 1. |
| `width`, `height` | number | The size of the whole picture, in pixels. |
