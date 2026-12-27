---
title: Python
weight: 3
description: Read documents from Python with the go-fast-docs package.
---

```sh
pip install go-fast-docs
```

## Read one file

`extract` gives the document as a dictionary. [The document model](../../model/) describes its fields:

```python {run=true}
import gofast

doc = gofast.extract("report.docx")

print(doc["metadata"]["title"])
for part in doc["parts"]:
    for block in part["blocks"]:
        if block["kind"] == "heading":
            print(block["level"], block["text"])
```

```text {output=true filename="Output"}
Annual report 2025
1 Annual report 2025
1 Visitors
1 Plans for 2026
```

With `format`, it gives a string:

```python {run=true}
import gofast

print(gofast.extract("notice.html", format="markdown"))
```

```markdown {output=true filename="Output"}
# Opening hours

We are open from **Tuesday to Saturday**, 10:00 to 18:00.

Reading room

| Day | Hours |
| --- | --- |
| Tuesday | 10:00 to 20:00 |

Draft: closed on 2 May.
```

If you have the bytes and not a file, use `extract_bytes`. The kind of file is told from the content:

```python {run=true}
import gofast

with open("report.pdf", "rb") as f:
    data = f.read()

doc = gofast.extract_bytes(data)
print(doc["source"]["format"], len(doc["parts"]), "pages")
```

```text {output=true filename="Output"}
pdf 2 pages
```

## Read many files

`extract_many` takes files, folders and archives. It gives a result for each document as soon as it is read, in order, and reads several files at once. A file that cannot be read is a result with an `error`, and the loop goes on:

```python {run=true}
import gofast

open("broken.pdf", "w").write("not a PDF file")

for result in gofast.extract_many(["broken.pdf", "message.eml", "report.pdf"]):
    if result.ok:
        print(result.path, "has", len(result.document["parts"]), "part(s)")
    elif result.error:
        print(result.path, "was not read:", result.error.kind)
    else:
        print(result.path, "was skipped:", result.skipped)
```

```text {output=true filename="Output"}
broken.pdf was not read: malformed
message.eml has 1 part(s)
report.pdf has 2 part(s)
```

One call of `extract_many` for a thousand files is much faster than a thousand calls of `extract`, because each call starts the `gofast` program once.

## Errors

`extract` raises an exception that says why a file could not be read. Each is a `gofast.ExtractError`:

| Exception | Why |
|---|---|
| `NotFound` | there is no such file; also a `FileNotFoundError` |
| `Unsupported` | no library reads this kind of file, or a feature it needs |
| `Malformed` | the file is too damaged to read |
| `PasswordRequired`, `WrongPassword` | the file is encrypted |
| `KeyRequired` | the file is encrypted for a certificate |
| `LimitExceeded` | the file passed a limit of size or time |

```python {run=true}
import gofast

try:
    gofast.extract("missing.pdf")
except gofast.NotFound:
    print("no such file")
except gofast.ExtractError as error:
    print("not read:", error.kind)
```

```text {output=true filename="Output"}
no such file
```

## Options

The options are those of the [command](../command/), by name, with `_` where the command has `-`:

```python {run=true}
import gofast

doc = gofast.extract("visitors.xlsx", cells=True, rounded=True)
table = doc["parts"][0]["blocks"][0]["table"]
print(table["rows"][1])
```

```text {output=true filename="Output"}
['2025-01-01', '1,410', '7.73%']
```

| Option | What it does |
|---|---|
| `spans=True` | adds bold, italic and links to the JSON |
| `cells=True` | adds the formulas and stored values of spreadsheet cells |
| `rounded=True` | gives numbers as the spreadsheet shows them |
| `images="data"` | adds the bytes of the pictures |
| `images_dir="pictures"` | saves the pictures to a folder, and links to them |
| `password="..."` | opens an encrypted file; it is never put on a command line |
| `timeout=60` | the longest that a file may take, in seconds |
| `workers=8` | files read at once, in `extract_many` |

`extract` with a `timeout` of its own raises Python's `subprocess.TimeoutExpired` when it passes. The [package's page](https://github.com/go-fast-docs/go-fast/blob/main/python/README.md) has the details.
