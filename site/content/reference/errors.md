---
title: Errors
weight: 3
description: Why a file could not be read, and the name of the error in each language.
---

An error means that there is no document. A file that is damaged in part gives a document with [warnings](../warnings/).

| `kind` | Python | Node.js | Go | Meaning |
|---|---|---|---|---|
| `not_found` | `NotFound` | `NotFoundError` | the error of `os.Open` | There is no such file. |
| `malformed` | `Malformed` | `MalformedError` | `ErrMalformed` | The file is too damaged to read, or is not what its name says. |
| `unsupported` | `Unsupported` | `UnsupportedError` | `ErrUnsupported` | go-fast does not read this kind of file, or a feature that the file needs. |
| `password_required` | `PasswordRequired` | `PasswordRequiredError` | `ErrPasswordRequired` | The file is encrypted, and no password was given. |
| `wrong_password` | `WrongPassword` | `WrongPasswordError` | `ErrWrongPassword` | The password does not open the file. |
| `key_required` | `KeyRequired` | `KeyRequiredError` | `ErrKeyRequired` | The file is encrypted for a certificate, and no key that fits was given. |
| `limit_exceeded` | `LimitExceeded` | `LimitExceededError` | `ErrLimitExceeded` | The file passed a [limit](../limits/). |
| `failed` | `ExtractError` | `ExtractError` | another error | Any other reason. The message says which. |

- **In Python and Node.js**, each is an `ExtractError` with the fields `kind` and `path`, and the message of the program.
- **In Go**, the errors are in the package `gofastcore`. Compare them with `errors.Is`. When the deadline of the context passes, the error is `context.DeadlineExceeded`.
- **On the command line**, the message is on standard error, and `kind` is in the [envelope](../output/#the-envelope).

A file gives the same error each time it is read with the same options. Only a time limit depends on how busy the computer is.
