# Security

`gofast` reads files from people who are not trusted: an upload, an
attachment, a crawl. It decides what a file is, opens archives, and hands
each document to the go-fast library of its format. This page says what it
promises, what it leaves to the caller, and how to report a problem.

## Reporting a vulnerability

Use GitHub's private reporting for this repository (the **Security** tab,
**Report a vulnerability**). Please do not open a public issue for something
that lets a file crash the library, exhaust memory, or read outside the
input. A file that reproduces the problem is the most useful thing to send.

A problem in one format may also be reported to the library that reads it; if
you do not know which, report it here.

Any of the following is a bug to report, whatever the file:

- a panic, a stack overflow, or a call that does not return;
- memory or time beyond what the limits allow;
- a file of an archive written to disk, or a file written outside the folders
  the command was given.

## What a file cannot do

| | |
|---|---|
| **Run anything** | Scripts, macros and formulas are never run; the libraries report them (`input.active_content`) |
| **Reach anything** | No network connection is made. Pictures, templates and parts a file names by an address are not fetched. For a page's pictures, the command looks whether a file lies beside the page, in its folder or below, and never opens it |
| **Fill the disk or the memory by an archive** | Members are read in place and not unpacked to disk; their number, their size and the depth of archives in archives have limits |
| **Stop a batch** | A file that fails, or takes longer than `-timeout` (30 seconds by default), is reported, and the next is read |

## What the caller decides

- **Limits.** [The command](docs/command.md) and [Archives](docs/archives.md) list them. The limit on text grows with the size of
  the file, so a service that reads files from strangers sets
  `-max-text-bytes` (`Limits.MaxTextBytes`) itself: a document may take 16
  times that limit in memory (go-fast-core's documentation, "How much text a file
  may become").
- **Time.** The command has `-timeout`; the package sets no limit of its own,
  so a program gives `Extract` a context with a deadline.
- **What is shown.** The libraries report what a file declares about the
  display of its content (`-exclude-display` leaves such text out), and do
  not judge. A program that feeds a model with documents from strangers has
  to treat extracted text as untrusted input.
- **Saved pictures.** A picture is saved as the file has it. An SVG can hold a
  script, which can run where the file itself is opened in a browser.

## What each library promises

- [go-fast-core](https://github.com/go-fast-docs/go-fast-core/blob/main/SECURITY.md)
- [go-fast-email](https://github.com/go-fast-docs/go-fast-email/blob/main/SECURITY.md)
- [go-fast-html](https://github.com/go-fast-docs/go-fast-html/blob/main/SECURITY.md)
- [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin/blob/main/SECURITY.md)
- [go-fast-odf](https://github.com/go-fast-docs/go-fast-odf/blob/main/SECURITY.md)
- [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml/blob/main/SECURITY.md)
- [go-fast-pdf](https://github.com/go-fast-docs/go-fast-pdf/blob/main/SECURITY.md)
- [go-fast-rtf](https://github.com/go-fast-docs/go-fast-rtf/blob/main/SECURITY.md)
- [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml/blob/main/SECURITY.md)
