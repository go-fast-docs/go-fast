---
title: Pictures and scans
weight: 4
description: Save the pictures of documents, and find the pages that need text recognition.
---

## Save the pictures

```sh {run=true}
gofast -images-dir pictures report.docx > report.json
ls pictures
jq -c '.parts[].blocks[] | select(.image) | {text, src: .image.src, loc}' report.json
```

```text {output=true filename="Output"}
f2fe2586216c6246162e585fab035bc4.png
{"text":"Bar chart: visitors in 2023, 2024 and 2025","src":"pictures/f2fe2586216c6246162e585fab035bc4.png","loc":{"offset":2028,"length":479}}
```

`text` is the description that the author gave, and `loc` is the place in the document. A model that reads pictures can so be given a picture with its description, the text around it, and its citation.

Pictures are saved as the file has them, whole: go-fast does not crop or shrink them. If the document shows only a part, [`crop`](../../model/pictures/#crop) says which.

## Find the pages without text

go-fast has no text recognition (OCR). A scanned page gives its picture and the warning `part.image_only`. This program lists the pages to send to a program for text recognition, and leaves the others alone:

```python {run=true}
import gofast

def pages_to_recognise(document):
    for part in document["parts"]:
        codes = {w["code"] for w in part.get("warnings", [])}
        if "part.image_only" in codes:
            yield part["number"]

doc = gofast.extract("report.pdf")
print("pages to recognise:", list(pages_to_recognise(doc)))
```

```text {output=true filename="Output"}
pages to recognise: []
```

Many scanners add a layer of recognised text under the picture. Such a page has the warning `part.image_text`. Its text is given, and is as good as the scanner's recognition was.

| Warning | What the page has | What you can do |
|---|---|---|
| `part.image_only` | pictures and no text | send it to text recognition |
| `part.image_text` | a picture with a layer of text | use the text, or recognise the page anew if the text is poor |
| `part.no_text` | nothing | nothing |
