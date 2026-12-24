# go-fast v0.13.0 beside other tools, round 1

Round 1 is a learning set: its files were opened, and go-fast was improved on them. These figures show where it stands on files it
has seen. Round 2, on files nobody has opened, is the fair test.

- **words**, **numbers**: the share, in per cent, of what two other tools agree on (web pages: what a browser shows; ods numbers,
  exact: the values stored in the files) that the tool gives. **exact**: the same value to 15 digits. **as shown**: rounded counts too.
- **no vote**: the same with one yardstick in which go-fast has no say and the other tools do. It favours the others.
- **headings, tables, links**: the number of files in which the tool marked at least one. 0 means the text has them unmarked.
- **seconds**: all files with 24 workers. Preliminary: one run while the texts were written to disk; the row with picture data is the
  median of three without writing. Round 2 has five runs or more of each on a quiet machine.
- **failed**: files that gave an error, a crash or a timeout. Many of them are damaged or encrypted.
- "–": not measured (words need three tools that read the format).
- In rtf, pandoc and kreuzberg read some Cyrillic, Polish and Czech files with the wrong code page in the same way, and those wrong
  words are part of the yardstick there.

## doc, 500 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 0 | 0 | 0 | 0.04 | 119 | 3 |
| go-fast, Markdown | – | – | – | 163 | 234 | 107 | 0.04 | 148 | 3 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.13 | 328 | 3 |
| kreuzberg | – | – | – | 1 | 0 | 0 | 0.09 | 1211 | 3 |

## docx, 500 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.7 | 99.7 | 99.8 | 99.8 | 99.9 | 1 | 0 | 1 | 0.09 | 203 | 0 |
| go-fast, Markdown | 99.7 | 99.7 | 99.8 | 99.8 | 99.9 | 142 | 274 | 149 | 0.09 | 202 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.23 | 489 | 0 |
| markitdown | 98.4 | 99.8 | 93.7 | 99.8 | 94.9 | 96 | 274 | 138 | 9.65 | 6037 | 1 |
| docx2txt | 98.1 | 98.2 | 92.4 | 94.1 | 93.5 | 1 | 0 | 1 | 0.40 | 1115 | 1 |
| kreuzberg | 98.0 | 99.3 | 89.8 | 95.7 | 91.3 | 1 | 0 | 55 | 0.20 | 1651 | 1 |
| pandoc | 97.8 | 99.1 | 94.6 | 99.0 | 95.9 | 1 | 1 | 1 | 9.48 | 7489 | 1 |
| python_docx | 94.9 | 96.1 | 85.9 | 91.3 | 88.5 | 1 | 0 | 1 | 0.50 | 2186 | 3 |

## eml, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 98.0 | 98.6 | 99.0 | 8 | 1 | 5 | 0.08 | 170 | 1 |
| go-fast, Markdown | 98.0 | 98.5 | 99.0 | 272 | 20 | 41 | 0.09 | 167 | 1 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.11 | 181 | 1 |
| stdlib_email | 97.9 | 99.1 | 99.5 | 6 | 1 | 4 | 0.07 | 718 | 0 |
| mail_parser | 97.9 | 90.6 | 96.9 | 6 | 1 | 4 | 0.07 | 752 | 0 |
| kreuzberg | 95.7 | 97.1 | 97.9 | 3 | 0 | 4 | 0.33 | 1245 | 0 |

## epub, 200 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 99.9 | 99.9 | 99.9 | 99.9 | 2 | 0 | 2 | 0.13 | 340 | 0 |
| go-fast, Markdown | 99.9 | 99.9 | 99.7 | 99.7 | 99.9 | 140 | 73 | 172 | 0.15 | 335 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.22 | 660 | 0 |
| ebooklib | 98.1 | 98.3 | 97.3 | 97.9 | 98.4 | 2 | 0 | 0 | 0.17 | 1269 | 0 |
| pandoc | 96.3 | 97.6 | 94.1 | 96.2 | 95.5 | 0 | 0 | 1 | 18.45 | 7381 | 4 |
| markitdown | 95.4 | 96.5 | 94.5 | 96.1 | 96.1 | 130 | 67 | 150 | 2.08 | 3825 | 4 |
| kreuzberg | 87.1 | 88.1 | 83.6 | 85.2 | 85.3 | 2 | 0 | 1 | 0.25 | 1597 | 12 |

## html, 3000 files

| tool | words | precision | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.8 | 93.6 | 99.0 | 99.5 | 7 | 0 | 2 | 0.28 | 299 | 0 |
| go-fast, Markdown | 99.8 | 93.4 | 99.2 | 99.6 | 2749 | 563 | 2859 | 0.35 | 276 | 0 |
| go-fast, everything with picture data | – | – | – | – | in JSON | in JSON | in JSON | 0.39 | 359 | 0 |
| go-fast, Markdown without what the page hides | 99.5 | 96.5 | 96.7 | 98.2 | 2732 | 545 | 2848 | 0.35 | 246 | 0 |
| markitdown | 99.0 | 93.1 | 98.4 | 99.1 | 2739 | 571 | 2843 | 5.37 | 4528 | 0 |
| bs4_lxml | 98.9 | 93.3 | 94.7 | 96.4 | 5 | 1 | 2 | 1.86 | 1851 | 0 |
| inscriptis | 98.8 | 94.9 | 95.2 | 97.2 | 0 | 0 | 2 | 0.90 | 1248 | 0 |
| html2text | 98.6 | 92.2 | 98.9 | 99.4 | 2682 | 529 | 2848 | 2.97 | 1115 | 1 |
| selectolax | 98.3 | 93.0 | 94.7 | 96.4 | 5 | 1 | 1 | 0.78 | 896 | 0 |
| resiliparse | 95.9 | 93.6 | 95.6 | 97.6 | 6 | 0 | 2 | 0.91 | 1029 | 0 |
| pandoc | 77.6 | 93.4 | 77.8 | 83.4 | 4 | 2 | 1 | 103.62 | 8354 | 2 |
| kreuzberg | 65.6 | 95.1 | 59.9 | 68.8 | 237 | 59 | 2530 | 0.73 | 2122 | 0 |

Scored again on 2026-12-24 with links apart (RULES.md). The words were, with the rule before: go-fast text 99.8, go-fast Markdown 99.4,
go-fast Markdown without what the page hides 99.2, markitdown 98.6, bs4_lxml 98.6, inscriptis 98.7, html2text 98.2, selectolax 97.9,
resiliparse 95.9, pandoc 77.5, kreuzberg 65.6.

## odp, 100 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 1 | 0 | 0 | 0.04 | 155 | 0 |
| go-fast, Markdown | – | – | – | 73 | 14 | 31 | 0.04 | 147 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.18 | 587 | 0 |
| odfpy | – | – | – | 3 | 0 | 0 | 0.93 | 1593 | 2 |

## ods, 200 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 100.0 | 99.7 | 100.0 | 0 | 0 | 1 | 1.11 | 324 | 1 |
| go-fast, Markdown | 100.0 | 99.7 | 100.0 | 199 | 197 | 22 | 1.15 | 376 | 1 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 1.14 | 347 | 1 |
| odfpy | 97.1 | 87.2 | 98.0 | 0 | 0 | 1 | – | – | – |
| calamine | 96.1 | 98.6 | 96.7 | 0 | 0 | 1 | 0.74 | 758 | 3 |
| kreuzberg | 96.0 | 98.6 | 96.9 | 0 | 0 | 1 | 1.46 | 1506 | 3 |

## odt, 300 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 100.0 | 100.0 | 100.0 | 100.0 | 100.0 | 0 | 0 | 0 | 0.07 | 179 | 0 |
| go-fast, Markdown | 100.0 | 100.0 | 100.0 | 100.0 | 100.0 | 66 | 173 | 69 | 0.06 | 165 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.09 | 423 | 0 |
| odfpy | 99.5 | 99.6 | 96.4 | 100.0 | 96.8 | 0 | 0 | 0 | 1.35 | 1660 | 2 |
| pandoc | 96.1 | 98.8 | 92.3 | 98.1 | 94.6 | 0 | 0 | 0 | 8.01 | 5757 | 0 |
| kreuzberg | 73.3 | 75.3 | 71.6 | 78.8 | 77.5 | 0 | 0 | 1 | 0.08 | 1504 | 0 |

## pdf, 1000 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 97.5 | 97.5 | 98.5 | 98.3 | 99.7 | 4 | 1 | 0 | 0.59 | 912 | 0 |
| go-fast, Markdown | 97.6 | 97.6 | 98.5 | 98.4 | 99.7 | 755 | 456 | 280 | 0.62 | 831 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 8.81 | 2929 | 0 |
| pypdfium2 | 97.3 | 97.6 | 98.7 | 98.6 | 99.2 | 6 | 1 | 0 | 1.17 | 1528 | 0 |
| pymupdf | 97.0 | 97.4 | 98.4 | 98.2 | 99.3 | 4 | 1 | 0 | 1.19 | 1891 | 0 |
| pdftotext | 97.0 | 97.5 | 98.3 | 98.3 | 99.6 | 5 | 1 | 0 | 2.07 | 1179 | 0 |
| kreuzberg | 96.7 | 97.0 | 97.9 | 97.8 | 98.8 | 8 | 1 | 0 | 2.70 | 3643 | 0 |
| pypdf | 95.6 | 96.1 | 97.5 | 97.6 | 98.8 | 5 | 1 | 0 | 17.52 | 2269 | 1 |
| markitdown | 94.3 | 94.8 | 97.1 | 97.1 | 98.7 | 3 | 425 | 2 | 79.66 | 7363 | 0 |
| pdfplumber | 93.9 | 94.4 | 97.4 | 97.5 | 98.7 | 3 | 1 | 2 | 47.78 | 3215 | 0 |
| pymupdf4llm | 86.7 | 87.0 | 88.1 | 88.0 | 89.4 | 722 | 403 | 0 | 731.73 | 13053 | 89 |

## ppt, 200 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 1 | 0 | 0 | 0.06 | 308 | 1 |
| go-fast, Markdown | – | – | – | 95 | 30 | 31 | 0.07 | 305 | 1 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.26 | 643 | 1 |
| kreuzberg | – | – | – | 1 | 0 | 0 | 0.05 | 1249 | 0 |

## pptx, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 97.9 | 98.2 | 0 | 0 | 0 | 0.09 | 581 | 4 |
| go-fast, Markdown | 99.9 | 97.9 | 98.2 | 207 | 72 | 93 | 0.10 | 547 | 4 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.40 | 1359 | 4 |
| markitdown | 99.5 | 98.4 | 99.0 | 213 | 69 | 0 | 4.40 | 5414 | 5 |
| kreuzberg | 93.5 | 84.9 | 88.0 | 0 | 0 | 0 | 0.13 | 1697 | 5 |
| python_pptx | 92.5 | 92.4 | 94.6 | 0 | 0 | 0 | 0.28 | 3090 | 5 |

## rtf, 500 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 98.6 | 98.6 | 99.9 | 99.9 | 100.0 | 1 | 0 | 0 | 0.09 | 147 | 0 |
| go-fast, Markdown | 98.6 | 98.6 | 99.7 | 99.7 | 100.0 | 100 | 155 | 99 | 0.09 | 174 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.09 | 201 | 0 |
| striprtf | 96.1 | 98.1 | 97.8 | 99.1 | 98.3 | 1 | 0 | 0 | 1.22 | 726 | 0 |
| kreuzberg | 94.2 | 99.1 | 96.9 | 98.9 | 97.8 | 1 | 0 | 0 | 0.40 | 1682 | 0 |
| pandoc | 73.6 | 79.3 | 92.0 | 95.2 | 93.5 | 0 | 0 | 0 | 11.01 | 6656 | 10 |

## xls, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 98.8 | 99.9 | 1 | 0 | 0 | 0.05 | 203 | 0 |
| go-fast, Markdown | 99.9 | 98.8 | 99.9 | 298 | 299 | 34 | 0.06 | 240 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.06 | 271 | 0 |
| kreuzberg | 95.8 | 98.2 | 98.8 | 4 | 0 | 0 | 0.18 | 1711 | 4 |
| calamine | 95.7 | 98.2 | 98.8 | 1 | 0 | 0 | 0.08 | 804 | 4 |
| xlrd | 94.2 | 93.9 | 94.4 | 1 | 0 | 0 | 0.18 | 733 | 13 |

## xlsx, 500 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.7 | 99.5 | 99.8 | 5 | 0 | 4 | 0.36 | 514 | 0 |
| go-fast, Markdown | 99.7 | 99.5 | 99.8 | 500 | 500 | 80 | 0.34 | 457 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.32 | 589 | 0 |
| kreuzberg | 99.9 | 98.8 | 99.2 | 5 | 0 | 3 | 1.25 | 2024 | 0 |
| markitdown | 98.4 | 96.0 | 98.8 | 495 | 495 | 3 | 25.45 | 8086 | 5 |
| calamine | 98.4 | 98.4 | 99.0 | 1 | 0 | 3 | 0.49 | 835 | 0 |
| openpyxl | 96.4 | 97.1 | 97.2 | 1 | 0 | 3 | 11.98 | 2332 | 5 |

## xml, 1000 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.5 | 99.1 | 99.6 | 3 | 1 | 2 | 0.18 | 162 | 0 |
| go-fast, Markdown | 99.5 | 99.1 | 99.6 | 843 | 838 | 205 | 0.20 | 186 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.21 | 287 | 0 |
| kreuzberg | 99.5 | 100.0 | 100.0 | 2 | 0 | 0 | 0.51 | 1238 | 13 |
| lxml_text | 86.5 | 96.5 | 96.8 | 2 | 0 | 0 | 0.05 | 763 | 36 |
