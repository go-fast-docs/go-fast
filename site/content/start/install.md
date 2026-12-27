---
title: Install
weight: 1
description: Install gofast on Linux, macOS and Windows, or as a package for Python, Node.js and Go.
---

`gofast` is one program with nothing to install beside it. It runs on Linux, macOS (13 or later) and Windows, on x86-64 and arm64.

## The command

{{< tabs >}}
{{< tab name="macOS" >}}
```sh
brew install AOShei/tap/gofast
```
{{< /tab >}}
{{< tab name="Windows" >}}
```sh
scoop bucket add aoshei https://github.com/AOShei/scoop-bucket
scoop install aoshei/gofast
```
{{< /tab >}}
{{< tab name="Debian, Ubuntu" >}}
Download the `.deb` file for your processor from the [latest release](https://github.com/go-fast-docs/go-fast/releases/latest), then:

```sh
sudo apt install ./gofast_*.deb
```
{{< /tab >}}
{{< tab name="Fedora, RHEL" >}}
Download the `.rpm` file for your processor from the [latest release](https://github.com/go-fast-docs/go-fast/releases/latest), then:

```sh
sudo dnf install ./gofast-*.rpm
```
{{< /tab >}}
{{< tab name="Go" >}}
With Go 1.26 or later:

```sh
go install github.com/go-fast-docs/go-fast/cmd/gofast@latest
```
{{< /tab >}}
{{< /tabs >}}

The [releases page](https://github.com/go-fast-docs/go-fast/releases/latest) also has the program alone, as a `.tar.gz` file (`.zip` for Windows). Unpack it and put `gofast` in a folder of your `PATH`.

Check that it runs:

```sh
gofast -version
```

## The packages

{{< tabs >}}
{{< tab name="Python" >}}
Python 3.10 or later:

```sh
pip install go-fast-docs
```

The package is named `go-fast-docs`, and its module `gofast`.
{{< /tab >}}
{{< tab name="Node.js" >}}
Node.js 22 or later:

```sh
npm install go-fast-docs
```
{{< /tab >}}
{{< tab name="Go" >}}
Go 1.26 or later:

```sh
go get github.com/go-fast-docs/go-fast
```
{{< /tab >}}
{{< /tabs >}}

The packages for Python and Node.js carry the `gofast` program of the same version, so you do not install the command as well. They have no other dependencies.

## Verify a download

Each release lists the SHA-256 of its files. GitHub also holds an attestation for each archive, which says that it was built from the tagged source by the project's release workflow. With the [GitHub CLI](https://cli.github.com):

```sh
gh attestation verify gofast_*_linux_amd64.tar.gz -R go-fast-docs/go-fast
```

## macOS says that the program cannot be opened

The macOS programs are not signed by Apple yet. Homebrew takes care of this. If you downloaded the archive with a browser, remove the mark that macOS puts on it:

```sh
xattr -d com.apple.quarantine gofast
```
