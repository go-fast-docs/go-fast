---
title: Warnings
weight: 8
description: How go-fast says that something was left out, repaired or uncertain.
---

A file is rarely perfect. go-fast gives what can be read, and says in `warnings` what could not. An error, with no document at all, means that nothing usable came out.

This is the warning of [report.docx](../../samples/report.docx), which has tracked changes:

```json {filename="report.docx: parts[0].warnings"}
[
  {
    "code": "text.tracked_changes",
    "severity": "info",
    "message": "1 insertion, 1 deletion; text is given with all changes accepted"
  }
]
```

A warning about one page, sheet or slide is in the `warnings` of that part. A warning about the file as a whole is in the `warnings` of the document.

## Fields of a warning

| Field | Type | Meaning |
|---|---|---|
| `code` | string | What happened, in a form that does not change. Compare this in a program. |
| `severity` | string | How much it matters: `info`, `warning` or `error`. |
| `message` | string | The details, for a person. The wording can change. |

## Severity

| `severity` | Meaning |
|---|---|
| `info` | Something you may want to know. Nothing is missing. |
| `warning` | Something is missing or less good than it could be, or the file can be read in more than one way. |
| `error` | Content is missing or cannot be trusted. |

A warning says what happened, and not what you should do.

## Codes that matter in most programs

| `code` | What happened |
|---|---|
| `part.image_only` | The page has pictures and no text, as a scan has. Send it to text recognition if you need its words. |
| `part.failed` | A page, sheet or slide could not be read. The others were. |
| `text.unmapped_glyphs` | The file does not say which letters some shapes stand for. They are missing, or `U+FFFD` stands for them. |
| `input.repaired` | The file is damaged, and was read in another way. |
| `input.unread_content` | The file holds something that is not read. The message says what, and how many. |
| `limit.exceeded` | A limit was reached, and the document is cut there. |
| `child.encrypted`, `child.failed`, `child.unsupported` | An embedded document was not read. |

[The list of all shared codes](https://github.com/go-fast-docs/go-fast-core/blob/main/docs/warnings.md) is in go-fast-core.

## Find the scanned pages

```python {run=true}
import gofast

for result in gofast.extract_many(["report.pdf", "report.docx"]):
    for part in result.document["parts"]:
        codes = [w["code"] for w in part.get("warnings", [])]
        if "part.image_only" in codes:
            print(result.path, "page", part["number"], "is a scan")
        else:
            print(result.path, part["kind"], part["number"], "has text")
```

```text {output=true filename="Output"}
report.pdf page 1 has text
report.pdf page 2 has text
report.docx body 1 has text
```
