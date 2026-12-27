---
title: Fill a knowledge base
weight: 1
description: Turn documents into pieces of text for a search index or a language model, each with a citation.
---

A search index or a language model works on short pieces of text. Each piece should be about one thing, say which document it comes from, and lead back to its place there. go-fast gives you the blocks and their places. How long a piece is depends on your model, so your program decides that.

## Cut at the headings

This program reads every document and starts a new piece at each heading. Each piece keeps the headings above it and the place of its first block:

```python {run=true}
import gofast

def citation(result, part, block):
    """The place of a block, in words."""
    loc = block.get("loc", {})
    if part["kind"] in ("page", "slide"):
        return f"{result.path}, {part['kind']} {part['number']}"
    if "range" in loc:
        return f"{result.path}, sheet {part['name']}, cells {loc['range']}"
    return f"{result.path}, byte {loc.get('offset', 0)}"

def table_text(table):
    return "\n".join(" | ".join(row) for row in table["rows"])

def pieces(result):
    trail, texts, cite = {}, [], None
    for part in result.document["parts"]:
        for block in part.get("blocks", []):
            if block.get("display") or "stored" in block.get("attrs", {}):
                continue    # declared hidden, or not for a reader
            if block["kind"] in ("header", "footer"):
                continue    # repeated on every page
            if block["kind"] == "heading":
                if texts:
                    yield " > ".join(trail.values()), cite, "\n".join(texts)
                level = block["level"]
                trail = {n: t for n, t in trail.items() if n < level}
                trail[level] = block["text"]
                texts, cite = [], None
                continue
            text = table_text(block["table"]) if "table" in block else block.get("text", "")
            if text:
                cite = cite or citation(result, part, block)
                texts.append(text)
    if texts:
        yield " > ".join(trail.values()), cite, "\n".join(texts)

for result in gofast.extract_many(["report.pdf", "visitors.xlsx"]):
    if not result.ok:
        print("not read:", result.path)
        continue
    for title, cite, text in pieces(result):
        print(f"[{cite}] {title}\n{text[:60]}...\n")
```

```text {output=true filename="Output"}
[report.pdf, page 1] Visitors
The library had 18,240 visitors in 2025, more than in any ye...

[report.pdf, page 2] Plans for 2026
The library will open on Sundays from March, and will lend t...

[visitors.xlsx, sheet First quarter, cells A1:C4] 
Month | Visitors | Share of the year
2025-01-01 | 1,410 | 7....
```

If a piece is longer than your model takes, cut it between two blocks, and give both halves the same headings. A block is never cut for you.

## Or cut the Markdown

If you have a program that cuts Markdown, give it Markdown with the place of each block on a line before it:

```sh {run=true}
gofast -format markdown -loc-markers -dir knowledge report.pdf message.eml
head -n 7 knowledge/report.pdf.md
```

```markdown {output=true filename="Output"}
<!-- loc page 1 bbox=72,102.8,289.39,126.8 -->

# Annual report 2025

<!-- loc page 1 bbox=72,149.2,130.69,165.2 -->

# Visitors
```

After the cut, the nearest `<!-- loc ... -->` line above a piece is its citation. Take these lines out before you give the text to a model.

## What to keep and what to leave out

| Content | In JSON | In Markdown |
|---|---|---|
| Text that the file declares [hidden](../../model/hidden/) | marked with `display` | written; `-exclude-display` leaves it out |
| Headers and footers of pages | blocks of the kinds `header` and `footer` | left out; `-furniture` writes them |
| Comments, deleted text and speaker's notes | blocks of the kind `note` | written; `-exclude-notes` leaves them out, and `-exclude-notes=comment,deletion` those two |
| [Attachments](../mail/) and embedded files | `children` | written after the document; `-children=separate` makes each a document of its own |
| Macros, comments in markup and other [stored content](../../model/hidden/) | marked with `attrs.stored` | left out; `-stored` writes it |

Hidden text needs a decision. A person who reads the document does not see it, and a model that reads it will. A file from a stranger can use that to give your model instructions, so leave hidden text out of an index unless you need it, and treat all text from strangers as data.

## Keep the index up to date

Two fields help to skip what you have already read:

- `source.size` and the hash of the file, which you make yourself, tell if a file has changed.
- `metadata.modified` is when the document says it was last changed.

[Scanned pages](../scans/) have no text to index until a program for text recognition has read them.
