---
title: Archives
weight: 10
description: How the files of zip, tar and gzip archives are read.
---

**Files:** `.zip`, `.tar`, `.tar.gz`, `.tgz`, `.gz`.

Each file of an archive is a document of its own, named by the archive and its path in it. Archives in archives are read too.

```sh {run=true}
python3 -m zipfile -c papers.zip report.pdf visitors.xlsx
gofast -format json papers.zip 2> /dev/null | jq -r '.source | [.name, .format] | @tsv'
```

```text {output=true filename="Output"}
papers.zip/report.pdf	pdf
papers.zip/visitors.xlsx	xlsx
```

Files are read in memory. Nothing is unpacked beside the archive.

## What is not read

- **Encrypted files in a zip archive**, and those compressed in rare ways (other than "deflate"). Each is an error of its own, and the others are read.
- **Other archives**, such as `.7z`, `.rar`, `.bz2` and `.xz`. Unpack them first.
- **Pictures, sound and programs** in an archive are skipped.

## Limits

An archive has [limits of its own](../../reference/limits/#archives). One that is made to decompress to a huge size is stopped or refused.

## In detail

[Archives](https://github.com/go-fast-docs/go-fast/blob/main/docs/archives.md) in the repository.
