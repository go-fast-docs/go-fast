---
title: Formats
weight: 5
cascade:
  type: docs
description: What go-fast reads of each format, what it does not read, and what can come out wrong.
---

Each page says what is read of a format, what is not, and what can come out wrong. The [home page](../#file-types) has the list of all extensions.

{{< cards >}}
{{< card link="pdf/" title="PDF and XPS" >}}
{{< card link="word/" title="Word" >}}
{{< card link="excel/" title="Excel" >}}
{{< card link="powerpoint/" title="PowerPoint and Visio" >}}
{{< card link="opendocument/" title="OpenDocument and RTF" >}}
{{< card link="mail/" title="Mail, calendars and contacts" >}}
{{< card link="web/" title="Web pages, e-books and text" >}}
{{< card link="data/" title="CSV, JSON, YAML and notebooks" >}}
{{< card link="xml/" title="XML" >}}
{{< card link="archives/" title="Archives" >}}
{{< /cards >}}

## The same for every format

- **The content decides, and not only the name.** A web page that is named `.xls`, or an RTF file that is named `.doc`, is read as what it is.
- **No picture is read as text.** go-fast has no text recognition, and does not read sound or video.
- **What is left out is said.** If a file has something that go-fast does not read and can tell, the warning `input.unread_content` says what and how many.
