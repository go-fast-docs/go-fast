---
title: Python functions
weight: 6
description: The functions, results and exceptions of the go-fast-docs package for Python.
---

```sh
pip install go-fast-docs
```

The package needs Python 3.10 or later, and has type hints. It holds the `gofast` program and runs it. [Getting started with Python](../../start/python/) has examples.

## extract

```python
gofast.extract(path, *, format="json", password=None, timeout=None, **options)
```

Reads one document. It returns a dictionary for `format="json"`, and a string for `"markdown"`, `"html"` and `"text"`.

- `options` are the [options of the command](../options/), with `_` for `-`. A name that does not exist raises `TypeError`.
- `timeout` is in seconds, for the whole call. When it passes, `subprocess.TimeoutExpired` is raised. Without it, the 30 seconds of the program count, and `LimitExceeded` is raised.
- A folder or an archive holds several documents, and raises `ValueError`: use `extract_many`.

## extract_bytes

```python
gofast.extract_bytes(data, *, format="json", password=None, timeout=None, **options)
```

Reads one document from `bytes`. The kind of file is told from the content. JSON, YAML, CSV and Markdown cannot be told from plain text, and are read as text: write them to a file with the right name.

## extract_many

```python
gofast.extract_many(paths, *, format="json", workers=None, password=None, timeout=None, **options)
```

Reads files, folders and archives with one run of the program. It is a generator that gives a `Result` for each document, in order, as soon as it is read.

- `workers` is how many files are read at once. The default is one for each processor.
- `timeout` is in seconds, for each file. A file that takes longer is a result with the error `LimitExceeded`. `0` is no limit.
- To stop early, leave the loop.

## Result

| Field | Meaning |
|---|---|
| `path` | The file; for a file of an archive, the archive and the path in it. |
| `ok` | `True` if there is a document. |
| `document` | The document, as `extract` returns it. |
| `error` | The `ExtractError`, if the file could not be read. |
| `skipped` | The reason, if there is no document and nothing failed. |

## version

```python
gofast.version()
```

The version of the program, such as `"v0.17.1"`.

## Exceptions

`ExtractError` is the base of all: `NotFound`, `Malformed`, `Unsupported`, `PasswordRequired`, `WrongPassword`, `KeyRequired` and `LimitExceeded`. [Errors](../errors/) says what each means. `NotFound` is also a `FileNotFoundError`.

| Field | Meaning |
|---|---|
| `kind` | Why, as a string: `"malformed"` and so on. |
| `path` | The file. |
| `message` | What the program said. |

## Another program

The environment variable `GOFAST_BINARY` names another `gofast` program to run in place of the one in the package.
