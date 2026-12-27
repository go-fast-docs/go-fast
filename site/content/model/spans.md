---
title: Formatting and links
weight: 6
description: Bold, italic and links within the text of a block.
---

The `text` of a block has no formatting in it. `-spans` adds what is bold, italic or a link, as ranges of the text:

```json {filename="report.docx: parts[0].blocks[2]" args="-spans"}
{
  "kind": "paragraph",
  "text": "The library had 18,240 visitors in 2025, more than in any year before. The figures are on our website.",
  "spans": [
    {"start": 16, "end": 31, "style": "bold"},
    {"start": 90, "end": 101, "href": "https://library.example/figures"}
  ],
  "loc": {"offset": 657, "length": 493}
}
```

Markdown and HTML have the formatting without this option.

## Fields of a span

| Field | Type | Meaning |
|---|---|---|
| `start`, `end` | number | The range, in **bytes** of the UTF-8 text. `end` is the first byte after it. |
| `style` | string | One or more of `bold`, `italic`, `underline`, `strike`, `code`, `sub` and `super`, joined with `+`: `bold+italic`. |
| `href` | string | Where a link leads: an address, or `#` and the name of a place in the document. |
| `anchor` | string | A name that the file gives this range, for links to it. |
| `display` | string | Set if the file declares only this range [hidden](../hidden/). Such a span is there without `-spans` too. |

Spans can overlap: a link can have a bold word in it.

## Bytes, not characters

`start` and `end` count bytes. In a text with letters outside ASCII, such as *é* or *漢*, a byte is not a character. Convert before you cut:

{{< tabs >}}
{{< tab name="Python" >}}
```python
part = text.encode("utf-8")[span["start"]:span["end"]].decode("utf-8")
```
{{< /tab >}}
{{< tab name="Node.js" >}}
```js
const part = Buffer.from(text).subarray(span.start, span.end).toString();
```
{{< /tab >}}
{{< tab name="Go" >}}
```go
part := text[span.Start:span.End]
```
{{< /tab >}}
{{< /tabs >}}
