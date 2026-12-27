---
title: Documents for the web
weight: 2
description: Convert a folder of documents to Markdown for a wiki or a static site, or to HTML.
---

## A folder to Markdown

```sh {run=true}
mkdir handbook && cp report.docx visitors.xlsx notice.html handbook
gofast -format markdown -images files -dir content handbook
find content -type f | sort
```

```text {output=true filename="Output"}
content/images/f2fe2586216c6246162e585fab035bc4.png
content/notice.html.md
content/report.docx.md
content/visitors.xlsx.md
```

Each document is one file. The pictures of all of them are in one folder, and the links to them work from where each file is. A picture that several documents use is saved once.

The name of the source file stays in the name, so that `report.docx` and `report.pdf` in one folder do not become one file. This gives a site generator plain names:

```sh {run=true}
mkdir pages && cp report.docx pages
gofast -format markdown -images files -dir out pages
for f in out/*.docx.md; do mv "$f" "${f%.docx.md}.md"; done
ls out
```

```text {output=true filename="Output"}
images
report.md
```

## Add front matter

Hugo, Jekyll, Docusaurus and others read a title and a date from the top of each Markdown file. They are in the metadata of the document:

```python {run=true}
import gofast, json

doc = gofast.extract("report.docx")
meta = doc["metadata"]
print("---")
print("title:", json.dumps(meta.get("title", "")))
print("date:", meta.get("created", ""))
print("---")
print(gofast.extract("report.docx", format="markdown")[:60])
```

```markdown {output=true filename="Output"}
---
title: "Annual report 2025"
date: 2026-01-12T09:30:00Z
---
# Annual report 2025

# Visitors

The library had **18,240 v
```

## A page of HTML

`-format html` writes a whole page, with headings, lists, tables, links and a plain style:

```sh {run=true}
gofast -format html -images files -o report.html report.docx
grep -o '<title>.*</title>' report.html
```

```html {output=true filename="Output"}
<title>Annual report 2025</title>
```

To put a document into a page of your own, take only the article:

```sh {run=true}
gofast -format html -fragment report.pdf | head -n 4
```

```html {output=true filename="Output"}
<article class="document" lang="en-GB" data-name="report.pdf">
<section id="page-1" data-part="page 1">
<h1><strong>Annual report 2025</strong></h1>
<h1><strong>Visitors</strong></h1>
```

The text of the document is escaped, and scripts of a web page are not copied. A saved picture is as the file has it: an SVG can hold a script, which can run if somebody opens that file by itself.

## What Markdown can hold

Markdown has headings, lists, tables, links, bold and italic, and so these stay. Colours, fonts, columns and page breaks do not. In a table with merged cells, the text is in the first of the cells, and the others are empty.

| Option | What it changes |
|---|---|
| `-emphasis=false` | no bold and italic |
| `-children=false` | no attachments and embedded files |
| `-exclude-display` | no text that the file declares [hidden](../../model/hidden/) |
| `-exclude-notes` | no comments, deleted text and other [notes](../../model/blocks/#note) |
| `-furniture` | with the headers and footers of pages |

## Leave out comments and deleted text

A Word document can hold the comments of its reviewers, and the text that tracked changes removed. Both are written unless you leave them out, and the deleted text is struck through. For a page that others will read, leave them out:

```sh {run=true}
gofast -format markdown report.docx | grep -A 2 painted
echo "--- without them:"
gofast -format markdown -exclude-notes=comment,deletion report.docx | grep -A 2 painted
```

```markdown {output=true filename="Output"}
The reading room will be painted in April.

~~March~~
--- without them:
The reading room will be painted in April.
```
