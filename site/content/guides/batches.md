---
title: Large batches and the cloud
weight: 8
description: Read thousands of files, in one run, in a container or in a serverless function.
---

## One run for many files

Give `gofast` a folder, an archive or many files at once. It reads one file on each processor, and writes the documents in the order of the files:

```sh {run=true}
mkdir batch && cp report.docx report.pdf visitors.xlsx batch && echo "not a PDF file" > batch/broken.pdf
gofast -envelope batch > result.jsonl 2> messages.txt || echo "exit status $?"
jq -r '[.path, (if .document then "read" elif .error then .error.kind else "skipped" end)] | @tsv' result.jsonl
```

```text {output=true filename="Output"}
exit status 1
batch/broken.pdf	malformed
batch/report.docx	read
batch/report.pdf	read
batch/visitors.xlsx	read
```

`-envelope` writes a line of JSON for every file: a document, an error with its kind, or the reason why it was skipped. So your program can tell which files to try again, without reading messages.

In Python and Node.js, `extract_many` and `extractMany` do this for you. Use one call for the whole batch: each call starts the program once.

## The errors and what to do

| `kind` | What happened | What you can do |
|---|---|---|
| `malformed` | the file is too damaged | nothing; keep its name |
| `unsupported` | go-fast does not read this kind of file | nothing; keep its name |
| `password_required`, `wrong_password`, `key_required` | the file is encrypted | [try with a password](../encrypted/) |
| `limit_exceeded` | it took too long, or is too large | try it alone, with a longer `-timeout` |
| `not_found` | the file is not there | check the path |
| `failed` | another reason, in `message` | read the message |

Reading a file again gives the same result, so do not repeat a failed file with the same options.

## Continue after a stop

With `-dir`, each document is written under another name and takes its own once it is whole. If a run is stopped, all files that are there are complete. To go on, read only what is missing:

```sh {run=true}
mkdir -p done && gofast -dir done batch/report.pdf 2> /dev/null
for f in batch/*; do [ -e "done/$(basename "$f").json" ] || echo "$f"; done
```

```text {output=true filename="Output"}
batch/broken.pdf
batch/report.docx
batch/visitors.xlsx
```

## Memory and processors

- **`-j` sets how many files are read at once.** Memory grows with it. If the largest files are the problem, use a smaller `-j`.
- **`GOMEMLIMIT` tells the program how much memory to aim for**, such as `GOMEMLIMIT=1500MiB` in a container of 2 GB. It then frees memory earlier. It is an aim and not a wall.
- **`GOMAXPROCS` bounds the processors.** In a Linux container with a limit of processors, the program takes that limit by itself.

## In a container

The program is one file and needs nothing beside it, so the image can be empty but for it:

```dockerfile
FROM golang:1.26 AS build
RUN CGO_ENABLED=0 go install github.com/go-fast-docs/go-fast/cmd/gofast@latest

FROM scratch
COPY --from=build /go/bin/gofast /gofast
USER 1000
ENTRYPOINT ["/gofast"]
```

```sh
docker run --rm --network none --read-only --memory 2g -e GOMEMLIMIT=1500MiB \
  -v "$PWD/documents:/in:ro" gofast -format markdown -timeout 20s /in/report.pdf
```

For a Python or Node.js service, install the package in your own image. It brings the program with it.

## In a serverless function

- **Read one document in one call**, from bytes: `extract_bytes` in Python, `extractBytes` in Node.js. Nothing is written to disk.
- **Set `timeout` below the limit of the function**, so that your program gets an error and is not stopped.
- **Set `max_text_bytes`** to fit the memory of the function: see [Files from strangers](../untrusted/).

```python {run=true}
import gofast

def handler(body: bytes) -> dict:
    try:
        text = gofast.extract_bytes(body, format="markdown", timeout=20, max_text_bytes=20_000_000)
        return {"status": 200, "body": text}
    except gofast.ExtractError as error:
        return {"status": 422, "body": error.kind}

with open("report.pdf", "rb") as f:
    print(handler(f.read())["status"])
with open("encrypted.xlsx", "rb") as f:
    print(handler(f.read()))
```

```text {output=true filename="Output"}
200
{'status': 422, 'body': 'password_required'}
```
