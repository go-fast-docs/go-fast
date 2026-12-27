# The package

```go
e := &gofast.Extractor{}
doc, err := e.Extract(ctx, r, size, &gofastcore.Options{Name: "report.pdf"})
```

- `Detect(name, mimeType, r, size)` says where an input goes (a `Kind`: a library and a format).
- `Extractor.Extract` reads any input. It sets no limit of time of its own: a program sets one by giving it a context with a deadline (`context.WithTimeout`), and a service that reads untrusted files must. When `Options.Child` is unset, embedded documents are read by `Extractor.Child`.
- `Extractor.Child` is a `gofastcore.ChildFunc` that any library's `Options.Child` can be set to.
- `Extractor.ChildReads` goes with `Child`: it says whether `Child` reads an embedded file, and `Extract` sets both when `Options.Child` is nil. The text drawn in the picture that stands for an embedded document (`picture_text`) is left out where the document is read, and given where it is not read, or is not opened within 256 KiB of decoded bytes for the look. The command sets it unless `-children=false` with text or Markdown output leaves embedded files out.
- `Extractor.Walk` calls a function for each file of an archive, with [their bounds](archives.md), for a program that reads members as documents of their own, as the command does. Its errors wrap go-fast-core's, as a library's do: `ErrLimit` wraps `gofastcore.ErrLimitExceeded`, `ErrArchive` `gofastcore.ErrMalformed`, and `Skipped.Err` says what kind of reason left a member out (`ErrLimitExceeded`, `ErrUnsupported` for an encrypted member, `ErrMalformed` for a damaged one), and `Skipped.Repaired` what was assumed of its name, as `Member.Repaired` does for a member that is read.

The go-fast libraries never import each other; this module imports them all. It requires each at a tagged release.
