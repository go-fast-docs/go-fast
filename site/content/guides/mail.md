---
title: Mail and attachments
weight: 5
description: Read messages, whole mailboxes and the files attached to them.
---

`.eml`, Outlook `.msg` and `winmail.dat` files are read as one message, and `.mbox` files as all their messages.

## A message and its attachments

The attachments are read with the message, whatever they are. They are in `children`, each a whole document:

```python {run=true}
import gofast

doc = gofast.extract("message.eml")
print(doc["metadata"]["title"])
for child in doc.get("children", []):
    source = child["source"]
    print("attached:", source["name"], source["format"])
    for part in child["parts"]:
        print("  ", part["kind"], part.get("name", ""))
```

```text {output=true filename="Output"}
Visitors in the first quarter
attached: visitors.xlsx xlsx
   sheet First quarter
```

An attachment can have attachments: a forwarded message with a zip file, and a PDF file in that. They are read down to four levels, or to the level that `-max-depth` gives.

In Markdown, the attachments follow the message:

```sh {run=true}
gofast -format markdown -o message.md message.eml
tail -n 8 message.md
```

```markdown {output=true filename="Output"}
## First quarter

| Month | Visitors | Share of the year |
| --- | --- | --- |
| 2025-01-01 | 1,410 | 7.73026315789474% |
| 2025-02-01 | 1,322 | 7.24780701754386% |
| 2025-03-01 | 1,458 | 7.99342105263158% |
```

## Each attachment as a document of its own

For a search index, a result should lead to the attachment, and not only to the message. `-children=separate` makes each a document, and `source.origin` says where it was:

```sh {run=true}
gofast -children=separate message.eml | jq -c '[.source.name, .source.origin.path, .source.origin.parent]'
```

```json {output=true filename="Output"}
["message.eml",null,null]
["visitors.xlsx","1","message.eml"]
```

## The fields of a message

The subject is the title. The other headers are in `metadata`:

```sh {run=true}
gofast message.eml | jq .metadata
```

```json {output=true filename="Output"}
{
  "title": "Visitors in the first quarter",
  "authors": [
    "Mira Lindqvist <mira@library.example>"
  ],
  "created": "2026-01-12T10:15:00+01:00",
  "extra": {
    "content-type": "multipart/mixed; boundary=\"part\"",
    "date": "Mon, 12 Jan 2026 10:15:00 +0100",
    "from": "Mira Lindqvist <mira@library.example>",
    "message-id": "<20260112-visitors@library.example>",
    "mime-version": "1.0",
    "subject": "Visitors in the first quarter",
    "to": "Board <board@library.example>"
  }
}
```

## When an attachment is not read

An attachment that is encrypted, damaged or of a kind that go-fast does not read is still listed in `children`, with its name and size and a warning: `child.encrypted`, `child.failed` or `child.unsupported`. The message itself is read.
