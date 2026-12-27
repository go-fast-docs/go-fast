---
title: Encrypted files
weight: 6
description: Open encrypted PDF, Office and OpenDocument files with a password or a private key.
---

## With a password

Put the password into an environment variable, and give its name. Other users of the computer can see a command line, but not the environment of your programs:

```sh {run=true}
export REPORT_PASSWORD=s3cret
gofast -format text -password-env REPORT_PASSWORD encrypted.xlsx > opened.txt && echo opened
```

```text {output=true filename="Output"}
opened
```

In Python and Node.js, use `password`. The packages hand it over the same way:

```python {run=true}
import gofast

for password in (None, "wrong", "s3cret"):
    try:
        doc = gofast.extract("encrypted.xlsx", password=password)
        print("opened,", doc["metadata"]["encrypted"])
    except gofast.PasswordRequired:
        print("a password is needed")
    except gofast.WrongPassword:
        print("the password is wrong")
```

```text {output=true filename="Output"}
a password is needed
the password is wrong
opened, True
```

The password is also tried on encrypted files inside the file, such as an attachment. One run has one password, so sort files with different passwords into one run for each.

A PDF file can forbid printing or copying and still open without a password. go-fast reads such a file as any other.

## With a private key

A PDF or Office file can be encrypted for a certificate in place of a password. Give the file of the private key (RSA, in PEM or DER form). You can give several keys, and the one that fits is used:

```sh
gofast -key alice.pem -key archive.pem contract.pdf
```

A file that needs a key and has none fails with `KeyRequired` in Python and `KeyRequiredError` in Node.js.

## What cannot be opened

- **Files under rights management** (Microsoft Purview, Azure RMS). Their keys are on a server, and go-fast makes no network connection.
- **Encrypted files in a zip archive.** Unpack the archive first.
- **Encrypted e-books** (DRM), and encrypted XPS files.
