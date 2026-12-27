---
title: CSV, JSON, YAML and notebooks
weight: 8
description: What is read of files with data, and how it becomes tables.
---

**Files:** `.csv`, `.tsv`, `.tab`; `.json`, `.jsonc`, `.jsonl`, `.ndjson`, `.jsonlines`, `.geojson`; `.yaml`, `.yml`; Jupyter notebooks `.ipynb`.

## What is read

| Content | How it comes out |
|---|---|
| CSV | One table. The separator is found from the file. |
| JSON and YAML | Cut along their structure: a list of records is a table, and the rest is code. |
| Notebooks | Text, code and results, in order. A result is given in the best form that it has, such as a table. |

```sh {run=true}
echo '[{"city":"Lyon","visitors":1410},{"city":"Lille","visitors":1322}]' > cities.json
gofast -format markdown cities.json 2> /dev/null
```

```markdown {output=true filename="Output"}
| city | visitors |
| --- | --- |
| "Lyon" | 1410 |
| "Lille" | 1322 |
```

`loc.anchor` has the path of a value, such as `spec.containers[0].env`, so that a search result can name its place.

## What can come out wrong

- **The name decides.** JSON, YAML and CSV cannot be told from plain text. Without the right extension they are read as text.
- **Column names of a CSV file** are its first row. The file does not say if that is so.
- **A JSON file with a mistake** is one block of code, and the metadata say where the mistake is.
- **Notebooks of the versions 1 and 2** are not read.

## In detail

[Tables, notebooks, JSON and YAML](https://github.com/go-fast-docs/go-fast-html/blob/main/docs/data.md), in the library [go-fast-html](https://github.com/go-fast-docs/go-fast-html).
