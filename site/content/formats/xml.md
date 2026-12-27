---
title: XML
weight: 9
description: How XML of any schema becomes a document, and the schemas with a profile.
---

**Files:** `.xml` of any schema; `.dita`, `.ditamap`, `.docbook`, `.tei`; feeds `.rss`, `.atom`; translation files `.xlf`, `.xliff`, `.tmx`, `.sdlxliff`, `.mxliff`, `.mqxliff`.

XML says how data is nested, and not what is a heading or a table. A **profile** says that for one schema. go-fast finds the profile from the content.

## Schemas with a profile

| Area | Profiles |
|---|---|
| Invoices | UBL (Peppol), Cross Industry Invoice (Factur-X, ZUGFeRD 2, XRechnung) |
| Laws and courts | Akoma Ntoso, CLML (United Kingdom), Formex (European Union), Légifrance and DILA (France), Canadian federal laws |
| Public tenders and administration | EU eForms, TED, BOAMP, Service-Public |
| Science, medicine, patents | JATS, PubMed, HL7 CDA, patents |
| Technical documentation | DITA, DocBook, S1000D, TEI |
| News | RSS, Atom, NewsML-G2, NITF |
| Translation | XLIFF 1 and 2, TMX |

## XML without a profile

All the text is read, each element with text as a paragraph, with the path of its element in `loc.element`. Attributes are notes; `-xml-attributes=false` leaves them out. Nothing is guessed from the names of elements, so there are no headings and tables.

For a schema of your own, write a profile: a small file that says which element is a title, a paragraph or a table. `-xml-profile FILE` uses it. [Profiles](https://github.com/go-fast-docs/go-fast-xml/blob/main/docs/profiles.md) explains the form, and [Drafting a profile](https://github.com/go-fast-docs/go-fast-xml/blob/main/docs/drafting.md) how to start one.

## What is not read

- **Anything outside the file.** Schemas, style sheets and entities at other addresses are never fetched.
- **What a style sheet would add**, such as the words "Invoice number" before a number.

## What can come out wrong

- **A file that says its schema wrongly**, or uses parts of it that the profile does not know, gives paragraphs for these parts, with the note `xml.unmapped_elements` among the warnings.

## In detail

[Profiles](https://github.com/go-fast-docs/go-fast-xml/blob/main/docs/profiles.md), [XML without a profile](https://github.com/go-fast-docs/go-fast-xml/blob/main/docs/generic.md), [Encodings](https://github.com/go-fast-docs/go-fast-xml/blob/main/docs/encodings.md), in the library [go-fast-xml](https://github.com/go-fast-docs/go-fast-xml).
