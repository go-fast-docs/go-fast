---
title: Mail, calendars and contacts
weight: 6
description: What is read of messages, mailboxes, Outlook files, calendars and contact lists.
---

**Files:** messages `.eml` and Outlook `.msg`; mailboxes `.mbox` and `.mbx`; `winmail.dat`; calendars `.ics`, `.ifb`, `.vcs`; contacts `.vcf`, `.vcard`.

[Mail and attachments](../../guides/mail/) has examples.

## What is read

| Content | How it comes out |
|---|---|
| Subject, sender, recipients, date | In the metadata. |
| The text | Paragraphs, with quoted text and the signature told apart. |
| The HTML form of the text | A document in `children`, also when the message has no plain text. |
| Attachments and attached messages | Documents in `children`. |
| Mailboxes | A part for each message. |
| Outlook appointments, tasks and contacts | Their details. |
| Calendars and contact lists | The entries, with their dates and details. |

## What is not read

- **Encrypted messages** (S/MIME, PGP). They are listed.
- **Signatures are not checked.** A signed message is read, and go-fast does not say if the signature is right.
- **Outlook data files** (`.pst`, `.ost`). Export the messages first.
- **Attachments that are only a link** to a file on a server. They are listed, and never fetched.
- **Fields that a user added** in Outlook, and the categories and flags of messages.

## What can come out wrong

- **Quoted text** is known by its `>`. A quotation that a program marks in another way is ordinary text.
- **Messages that do not say their character set** are read in the set their bytes show. Where none is certain, some letters are `U+FFFD`; `-charset` gives the set to use.

## In detail

[Messages and mailboxes](https://github.com/go-fast-docs/go-fast-email/blob/main/docs/messages.md), [Calendars and contacts](https://github.com/go-fast-docs/go-fast-email/blob/main/docs/calendars.md), [What is read](https://github.com/go-fast-docs/go-fast-email/blob/main/docs/formats.md), in the library [go-fast-email](https://github.com/go-fast-docs/go-fast-email).
