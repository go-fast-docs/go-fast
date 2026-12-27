---
title: Moving from other tools
weight: 6
cascade:
  type: docs
description: How to do with go-fast what you do now with another library.
---

Each page shows the code you have and the code that takes its place, what you gain, and what the other tool does that go-fast does not.

{{< cards >}}
{{< card link="pypdf/" title="From pypdf and pdfplumber" >}}
{{< card link="python-docx/" title="From python-docx and openpyxl" >}}
{{< card link="markitdown/" title="From markitdown" >}}
{{< card link="pandoc/" title="From pandoc" >}}
{{< /cards >}}

go-fast reads documents. It does not change them or make new ones, so keep the other tool for that. [The comparison](https://github.com/go-fast-docs/go-fast/blob/main/docs/comparison.md) has the measured speed and accuracy of 27 tools on the same files, also where another one is ahead.
