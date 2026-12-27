# Install

**Binaries**, from v0.7.0: the [releases page](https://github.com/go-fast-docs/go-fast/releases) has `gofast` for Linux, macOS and Windows, on amd64 (x86-64) and arm64, as `.tar.gz` (`.zip` for Windows), with LICENSE, NOTICE, README.md and CHANGELOG.md. Unpack it and put `gofast` on your `PATH`. Each release lists the SHA-256 of every archive, and GitHub holds a build-provenance attestation for each, which says it was built from the tagged source by this repository's release workflow. From v0.8.0:

```
gh attestation verify gofast_0.8.0_linux_amd64.tar.gz -R go-fast-docs/go-fast
```

v0.7.0 to v0.7.4 were built before the repository moved to the go-fast-docs organisation; their attestations are held under its former owner:

```
gh attestation verify gofast_0.7.4_linux_amd64.tar.gz --owner AOShei
```

**Homebrew**, on macOS, from v0.7.1:

```
brew install AOShei/tap/gofast
```

The macOS binaries are not signed by Apple yet. The Homebrew cask removes the mark macOS puts on what is downloaded; a binary downloaded with a browser keeps it, and macOS will not run it until it is removed: `xattr -d com.apple.quarantine gofast`.

**Linux packages**, from v0.8.1: each release has a `.deb` and an `.rpm` for amd64 and arm64, which install `gofast` in `/usr/bin`:

```
sudo apt install ./gofast_0.8.1_amd64.deb        # Debian, Ubuntu
sudo dnf install ./gofast-0.8.1-1.x86_64.rpm     # Fedora, RHEL
```

They are not in a package repository: a new version is installed the same way.

**Scoop**, on Windows, from v0.8.1:

```
scoop bucket add aoshei https://github.com/AOShei/scoop-bucket
scoop install aoshei/gofast
```

**Python**, from v0.7.2, on Linux, macOS (13 or later) and Windows, x86-64 and arm64, Python 3.10 or later:

```
pip install go-fast-docs
```

```python
import gofast

doc = gofast.extract("report.pdf")                 # the JSON model, as a dict
md = gofast.extract("notes.docx", format="markdown")
for r in gofast.extract_many(["inbox/", "archive.zip"]):
    print(r.path, r.document if r.ok else r.error)
```

The package carries the `gofast` binary of its version and runs it; installing it also installs the command. Its documentation is [python/README.md](../python/README.md).

**Node.js**, on the same platforms, Node 22 or later, from v0.8.2:

```
npm install go-fast-docs
```

```js
import { extract, extractMany } from 'go-fast-docs';

const doc = await extract('report.pdf');            // the JSON model, as an object
for await (const r of extractMany(['inbox/', 'archive.zip'])) {
  console.log(r.path, r.ok ? r.document : r.error);
}
```

As the Python package does, it runs the `gofast` binary of its version, which npm installs with it from the package for the platform (`@go-fast-docs/linux-x64`, ...); `npx gofast` is the command. Its documentation is [npm/go-fast-docs/README.md](../npm/go-fast-docs/README.md).

**With Go** 1.26 or later:

```
go install github.com/go-fast-docs/go-fast/cmd/gofast@latest
```
