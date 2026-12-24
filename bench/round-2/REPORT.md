# go-fast v0.13.1 beside other tools, round 2

8,900 files that nobody had opened, drawn by script from Common Crawl CC-MAIN-2026-51 after go-fast v0.13.1 was released and the
rules were fixed. No setting and no rule was changed between the draw and the first figures. One rule was changed after them, for
web pages alone, and both rounds were scored again from the same texts: see there.

- **words**, **numbers**: the share, in per cent, of what two other tools agree on (web pages: what a browser shows; ods numbers,
  exact: the values stored in the files) that the tool gives. **exact**: the same value to 15 digits. **as shown**: rounded counts too.
- **no vote**: the same with one yardstick in which go-fast has no say and the other tools do. It favours the others.
- **headings, tables, links**: the number of files in which the tool marked at least one. 0 means the text has them unmarked.
- **seconds**: all files with 24 workers, the median of five runs on a quiet machine (pymupdf4llm: three). The tables at the end have the
  range, and the times with one worker.
- **failed**: files that gave an error, a crash or a timeout. Many of them are damaged or encrypted.
- "–": not measured (words need three tools that read the format).

## doc, 500 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 2 | 0 | 0 | 0.06 | 181 | 2 |
| go-fast, Markdown | – | – | – | 165 | 266 | 107 | 0.06 | 179 | 2 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.28 | 746 | 2 |
| kreuzberg | – | – | – | 2 | 0 | 0 | 0.15 | 1305 | 4 |

## docx, 500 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 99.9 | 99.7 | 99.7 | 99.8 | 0 | 0 | 0 | 0.15 | 183 | 0 |
| go-fast, Markdown | 99.9 | 99.9 | 99.6 | 99.6 | 99.8 | 155 | 277 | 139 | 0.16 | 202 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.30 | 601 | 0 |
| markitdown | 98.6 | 99.9 | 95.0 | 99.8 | 96.0 | 101 | 278 | 124 | 33.67 | 6428 | 2 |
| pandoc | 98.0 | 99.5 | 95.6 | 99.3 | 96.6 | 0 | 1 | 0 | 15.28 | 7531 | 3 |
| docx2txt | 98.0 | 98.4 | 92.7 | 94.5 | 93.6 | 0 | 0 | 0 | 1.52 | 1039 | 3 |
| kreuzberg | 97.9 | 99.4 | 90.5 | 95.5 | 91.6 | 1 | 0 | 35 | 0.38 | 1517 | 3 |
| python_docx | 94.6 | 96.1 | 86.9 | 91.7 | 88.7 | 0 | 0 | 0 | 1.98 | 2216 | 3 |

## eml, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 98.5 | 98.3 | 98.9 | 3 | 0 | 3 | 0.07 | 176 | 0 |
| go-fast, Markdown | 98.5 | 98.2 | 98.7 | 262 | 20 | 42 | 0.08 | 183 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.52 | 332 | 0 |
| kreuzberg | 96.4 | 95.3 | 97.9 | 2 | 0 | 3 | 0.24 | 1485 | 0 |
| mail_parser | 96.1 | 88.4 | 94.3 | 2 | 0 | 2 | 0.08 | 839 | 0 |
| stdlib_email | 95.3 | 96.8 | 97.1 | 2 | 0 | 2 | 0.08 | 735 | 0 |

## epub, 200 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 99.9 | 99.7 | 99.7 | 99.8 | 1 | 0 | 0 | 0.12 | 249 | 0 |
| go-fast, Markdown | 99.9 | 99.9 | 99.5 | 99.5 | 99.7 | 140 | 73 | 162 | 0.14 | 254 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.17 | 424 | 0 |
| ebooklib | 98.8 | 99.0 | 97.2 | 97.9 | 97.8 | 1 | 0 | 0 | 0.15 | 1105 | 2 |
| pandoc | 97.3 | 97.5 | 95.8 | 96.4 | 96.3 | 0 | 0 | 0 | 38.48 | 7794 | 5 |
| markitdown | 96.8 | 96.9 | 96.6 | 96.7 | 98.4 | 134 | 67 | 143 | 0.96 | 4016 | 2 |
| kreuzberg | 85.9 | 85.9 | 83.8 | 84.5 | 84.5 | 1 | 0 | 0 | 0.23 | 1447 | 13 |

## html, 3000 files

| tool | words | precision | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.7 | 92.1 | 98.6 | 99.2 | 8 | 0 | 3 | 0.27 | 348 | 0 |
| go-fast, Markdown | 99.7 | 92.0 | 99.0 | 99.5 | 2744 | 595 | 2860 | 0.36 | 299 | 0 |
| go-fast, everything with picture data | – | – | – | – | in JSON | in JSON | in JSON | 0.40 | 320 | 0 |
| go-fast, Markdown without what the page hides | 99.5 | 95.5 | 96.3 | 97.9 | 2725 | 580 | 2850 | 0.35 | 327 | 0 |
| markitdown | 99.0 | 91.7 | 98.4 | 99.1 | 2739 | 611 | 2847 | 5.44 | 4875 | 0 |
| bs4_lxml | 98.8 | 92.0 | 94.5 | 96.1 | 9 | 0 | 2 | 2.04 | 1807 | 0 |
| html2text | 98.8 | 91.0 | 99.0 | 99.5 | 2680 | 566 | 2862 | 27.13 | 1178 | 0 |
| inscriptis | 98.7 | 93.5 | 95.0 | 97.0 | 0 | 0 | 2 | 1.03 | 1298 | 0 |
| selectolax | 98.3 | 91.9 | 94.6 | 96.2 | 9 | 0 | 2 | 2.58 | 732 | 0 |
| resiliparse | 95.4 | 92.4 | 94.4 | 96.8 | 7 | 0 | 3 | 2.82 | 971 | 0 |
| pandoc | 76.7 | 92.8 | 78.5 | 84.6 | 6 | 1 | 7 | 88.64 | 10041 | 3 |
| kreuzberg | 65.0 | 94.4 | 59.3 | 68.2 | 219 | 62 | 2511 | 0.77 | 1986 | 0 |

Scored again on 2026-12-24 with links apart (RULES.md). The words were, with the rule before: go-fast text 99.7, go-fast Markdown 99.2,
go-fast Markdown without what the page hides 99.0, markitdown 98.6, bs4_lxml 98.3, html2text 98.3, inscriptis 98.6, selectolax 97.8,
resiliparse 95.4, pandoc 76.6, kreuzberg 64.9.

## odp, 100 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 2 | 0 | 0 | 0.04 | 215 | 0 |
| go-fast, Markdown | – | – | – | 70 | 16 | 36 | 0.04 | 233 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.24 | 902 | 0 |
| odfpy | – | – | – | 2 | 0 | 0 | 0.69 | 1799 | 3 |

## ods, 200 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 100.0 | 99.7 | 100.0 | 0 | 0 | 0 | 0.75 | 365 | 0 |
| go-fast, Markdown | 100.0 | 99.7 | 100.0 | 199 | 199 | 22 | 0.77 | 392 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.75 | 379 | 0 |
| kreuzberg | 98.0 | 99.3 | 98.2 | 2 | 0 | 0 | 2.59 | 3966 | 2 |
| calamine | 98.0 | 99.3 | 97.8 | 0 | 0 | 0 | 1.28 | 3010 | 2 |
| odfpy | 96.5 | 88.1 | 98.2 | 2 | 0 | 0 | 40.33 | 3769 | 2 |

## odt, 300 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 100.0 | 100.0 | 100.0 | 100.0 | 100.0 | 0 | 0 | 0 | 0.24 | 205 | 0 |
| go-fast, Markdown | 100.0 | 100.0 | 100.0 | 100.0 | 100.0 | 81 | 164 | 77 | 0.25 | 228 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.27 | 394 | 0 |
| odfpy | 99.9 | 100.0 | 96.1 | 100.0 | 96.2 | 0 | 0 | 0 | 14.86 | 1939 | 0 |
| pandoc | 94.7 | 98.9 | 92.0 | 98.4 | 93.8 | 5 | 0 | 0 | 61.15 | 7152 | 4 |
| kreuzberg | 73.9 | 77.4 | 73.0 | 80.2 | 77.9 | 1 | 0 | 1 | 0.24 | 1533 | 1 |

## pdf, 1000 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 97.0 | 97.0 | 98.4 | 98.4 | 99.4 | 5 | 0 | 4 | 0.55 | 995 | 1 |
| go-fast, Markdown | 97.0 | 97.0 | 98.4 | 98.4 | 99.4 | 735 | 443 | 263 | 0.59 | 1003 | 1 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 3.65 | 2420 | 1 |
| pypdfium2 | 97.1 | 97.3 | 98.8 | 98.8 | 99.4 | 10 | 0 | 2 | 1.12 | 1576 | 1 |
| pdftotext | 97.1 | 97.6 | 98.4 | 98.5 | 99.5 | 7 | 1 | 4 | 1.81 | 1124 | 1 |
| pymupdf | 96.8 | 97.3 | 98.4 | 98.4 | 99.6 | 7 | 0 | 2 | 1.28 | 2328 | 0 |
| kreuzberg | 96.8 | 97.0 | 98.4 | 98.4 | 99.1 | 12 | 0 | 4 | 2.65 | 3690 | 1 |
| pypdf | 95.4 | 96.0 | 97.9 | 98.0 | 99.6 | 10 | 0 | 4 | 15.98 | 2841 | 2 |
| markitdown | 94.0 | 94.5 | 97.0 | 97.0 | 99.0 | 5 | 406 | 6 | 49.79 | 6532 | 1 |
| pdfplumber | 93.8 | 94.3 | 97.0 | 97.0 | 98.7 | 7 | 1 | 6 | 39.99 | 3202 | 1 |
| pymupdf4llm | 87.3 | 87.7 | 89.0 | 89.1 | 90.0 | 725 | 357 | 2 | 662.97 | 13146 | 81 |

## ppt, 200 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | – | – | – | 0 | 0 | 0 | 0.08 | 509 | 5 |
| go-fast, Markdown | – | – | – | 100 | 29 | 38 | 0.08 | 466 | 5 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.21 | 876 | 5 |
| kreuzberg | – | – | – | 0 | 0 | 0 | 0.06 | 1360 | 1 |

## pptx, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.9 | 97.6 | 97.8 | 2 | 0 | 0 | 0.10 | 634 | 5 |
| go-fast, Markdown | 99.9 | 97.6 | 97.8 | 203 | 84 | 102 | 0.10 | 664 | 5 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.34 | 1320 | 5 |
| markitdown | 99.8 | 98.9 | 99.2 | 207 | 83 | 0 | 0.80 | 5551 | 6 |
| kreuzberg | 93.8 | 82.3 | 86.7 | 3 | 0 | 0 | 0.11 | 1520 | 7 |
| python_pptx | 92.4 | 93.5 | 94.7 | 2 | 0 | 0 | 0.26 | 2635 | 6 |

## rtf, 500 files

| tool | words | words, no vote for go-fast | numbers, exact | exact, no vote | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.8 | 99.8 | 100.0 | 100.0 | 100.0 | 1 | 0 | 0 | 0.11 | 197 | 0 |
| go-fast, Markdown | 99.8 | 99.8 | 100.0 | 100.0 | 100.0 | 124 | 155 | 98 | 0.21 | 241 | 0 |
| go-fast, everything with picture data | – | – | – | – | – | in JSON | in JSON | in JSON | 0.19 | 252 | 0 |
| striprtf | 98.0 | 99.6 | 97.6 | 99.6 | 98.7 | 1 | 0 | 0 | 1.12 | 739 | 0 |
| kreuzberg | 96.1 | 99.2 | 97.2 | 98.0 | 98.0 | 2 | 0 | 0 | 9.73 | 1761 | 0 |
| pandoc | 75.6 | 78.8 | 90.6 | 93.1 | 92.3 | 1 | 0 | 0 | 9.04 | 6745 | 10 |

## xls, 300 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.5 | 99.0 | 99.7 | 1 | 0 | 0 | 0.07 | 223 | 1 |
| go-fast, Markdown | 99.6 | 99.0 | 99.7 | 294 | 298 | 34 | 0.08 | 227 | 1 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.08 | 269 | 1 |
| kreuzberg | 97.3 | 97.3 | 97.9 | 0 | 0 | 0 | 0.20 | 1572 | 8 |
| calamine | 97.3 | 97.4 | 97.9 | 0 | 0 | 0 | 0.09 | 710 | 8 |
| xlrd | 93.5 | 93.3 | 94.5 | 0 | 0 | 0 | 0.19 | 741 | 18 |

## xlsx, 500 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.7 | 99.5 | 99.9 | 7 | 0 | 1 | 0.28 | 467 | 0 |
| go-fast, Markdown | 99.7 | 99.5 | 99.9 | 500 | 500 | 65 | 0.31 | 558 | 0 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.30 | 533 | 0 |
| kreuzberg | 99.5 | 99.4 | 99.2 | 4 | 0 | 1 | 1.94 | 6340 | 1 |
| calamine | 98.3 | 99.1 | 99.0 | 2 | 0 | 1 | 3.18 | 6272 | 0 |
| markitdown | 96.8 | 94.8 | 97.3 | 488 | 488 | 1 | 25.15 | 13246 | 12 |
| openpyxl | 95.6 | 96.7 | 96.8 | 2 | 0 | 1 | 2.71 | 2006 | 10 |

## xml, 1000 files

| tool | words | numbers, exact | numbers, as shown | headings | tables | links | seconds | peak MB | failed |
|---|---|---|---|---|---|---|---|---|---|
| go-fast, text | 99.4 | 99.4 | 99.8 | 3 | 0 | 4 | 0.16 | 307 | 1 |
| go-fast, Markdown | 99.4 | 99.4 | 99.8 | 829 | 824 | 164 | 0.17 | 305 | 1 |
| go-fast, everything with picture data | – | – | – | in JSON | in JSON | in JSON | 0.20 | 379 | 1 |
| kreuzberg | 99.9 | 100.0 | 100.0 | 2 | 0 | 3 | 0.33 | 1441 | 13 |
| lxml_text | 87.7 | 97.5 | 97.9 | 1 | 0 | 3 | 0.09 | 814 | 36 |

## Times in detail

Seconds for all files of the format, the median and the range of the timed runs; processor time is with 24 workers.

| format | tool | 1 worker | 24 workers | processor time | runs |
|---|---|---|---|---|---|
| doc | go-fast-text | 0.28 (0.27–0.29) | 0.06 (0.05–0.06) | 0.6 | 5 |
| doc | go-fast | 0.31 (0.29–0.31) | 0.06 (0.06–0.07) | 0.7 | 5 |
| doc | kreuzberg | 0.81 (0.80–0.82) | 0.15 (0.14–0.17) | 3.5 | 5 |
| doc | go-fast-all | 0.87 (0.86–0.89) | 0.28 (0.27–0.28) | 1.6 | 5 |
| docx | go-fast-text | 0.70 (0.69–0.72) | 0.15 (0.15–0.16) | 1.6 | 5 |
| docx | go-fast | 0.72 (0.71–0.75) | 0.16 (0.15–0.16) | 1.7 | 5 |
| docx | go-fast-all | 1.34 (1.31–1.35) | 0.30 (0.30–0.33) | 2.5 | 5 |
| docx | kreuzberg | 1.49 (1.48–1.50) | 0.38 (0.37–0.40) | 4.6 | 5 |
| docx | docx2txt | 4.66 (4.64–4.70) | 1.52 (1.47–1.53) | 9.1 | 5 |
| docx | python_docx | 7.52 (7.48–7.63) | 1.98 (1.90–2.00) | 14.2 | 5 |
| docx | pandoc | 74.57 (74.30–74.72) | 15.28 (15.05–15.62) | 200.4 | 5 |
| docx | markitdown | 103.39 (102.77–103.99) | 33.67 (33.06–34.91) | 196.1 | 5 |
| eml | go-fast-text | 0.23 (0.23–0.24) | 0.07 (0.07–0.07) | 0.4 | 5 |
| eml | go-fast | 0.25 (0.25–0.25) | 0.08 (0.07–0.08) | 0.4 | 5 |
| eml | stdlib_email | 0.30 (0.29–0.30) | 0.08 (0.06–0.11) | 1.9 | 5 |
| eml | mail_parser | 0.29 (0.28–0.29) | 0.08 (0.07–0.10) | 2.4 | 5 |
| eml | kreuzberg | 0.71 (0.70–0.71) | 0.24 (0.23–0.25) | 3.4 | 5 |
| eml | go-fast-all | 1.16 (1.13–1.16) | 0.52 (0.51–0.53) | 1.4 | 5 |
| epub | go-fast-text | 0.66 (0.65–0.66) | 0.12 (0.10–0.13) | 1.3 | 5 |
| epub | go-fast | 0.70 (0.68–0.72) | 0.14 (0.12–0.15) | 1.4 | 5 |
| epub | ebooklib | 0.84 (0.84–0.86) | 0.15 (0.12–0.16) | 3.6 | 5 |
| epub | go-fast-all | 0.94 (0.92–0.95) | 0.17 (0.14–0.18) | 2.0 | 5 |
| epub | kreuzberg | 1.62 (1.61–1.62) | 0.23 (0.22–0.26) | 4.7 | 5 |
| epub | markitdown | 6.54 (6.50–6.57) | 0.96 (0.92–1.07) | 24.4 | 5 |
| epub | pandoc | 75.20 (74.13–76.02) | 38.48 (37.93–39.92) | 194.4 | 5 |
| html | go-fast-text | 2.03 (1.99–2.07) | 0.27 (0.27–0.28) | 5.1 | 5 |
| html | go-fast-visible | 2.51 (2.48–2.57) | 0.35 (0.34–0.37) | 6.3 | 5 |
| html | go-fast | 2.58 (2.51–2.75) | 0.36 (0.35–0.36) | 6.3 | 5 |
| html | go-fast-all | 3.04 (3.03–3.08) | 0.40 (0.39–0.41) | 7.4 | 5 |
| html | kreuzberg | 8.67 (8.65–8.68) | 0.77 (0.75–0.81) | 16.4 | 5 |
| html | inscriptis | 10.74 (10.69–10.80) | 1.03 (0.94–1.22) | 22.2 | 5 |
| html | bs4_lxml | 21.54 (21.39–21.71) | 2.04 (2.00–2.10) | 48.0 | 5 |
| html | selectolax | 3.86 (3.83–3.86) | 2.58 (2.51–2.76) | 6.3 | 5 |
| html | resiliparse | 5.01 (4.95–5.10) | 2.82 (2.75–2.91) | 8.7 | 5 |
| html | markitdown | 63.14 (62.62–63.21) | 5.44 (5.33–5.59) | 133.9 | 5 |
| html | html2text | 63.60 (62.13–65.40) | 27.13 (26.65–27.17) | 87.5 | 5 |
| html | pandoc | 676.00 (672.37–677.06) | 88.64 (85.60–120.64) | 1495.2 | 3 |
| odp | go-fast | 0.25 (0.24–0.25) | 0.04 (0.04–0.05) | 0.5 | 5 |
| odp | go-fast-text | 0.24 (0.24–0.24) | 0.04 (0.04–0.05) | 0.5 | 5 |
| odp | go-fast-all | 1.06 (1.04–1.07) | 0.24 (0.22–0.24) | 2.0 | 5 |
| odp | odfpy | 5.80 (5.73–5.82) | 0.69 (0.66–0.84) | 12.8 | 5 |
| ods | go-fast-text | 1.33 (1.33–1.36) | 0.75 (0.73–0.75) | 2.3 | 5 |
| ods | go-fast-all | 1.39 (1.38–1.42) | 0.75 (0.73–0.77) | 2.3 | 5 |
| ods | go-fast | 1.39 (1.35–1.42) | 0.77 (0.75–0.77) | 2.3 | 5 |
| ods | calamine | 2.17 (2.17–2.24) | 1.28 (1.25–1.29) | 3.6 | 5 |
| ods | kreuzberg | 5.29 (5.25–5.37) | 2.59 (2.53–2.64) | 8.5 | 5 |
| ods | odfpy | 73.33 (64.96–80.96) | 40.33 (38.56–41.94) | 97.8 | 5 |
| odt | go-fast-text | 0.54 (0.52–0.54) | 0.24 (0.24–0.25) | 1.1 | 5 |
| odt | kreuzberg | 0.67 (0.67–0.68) | 0.24 (0.23–0.26) | 3.4 | 5 |
| odt | go-fast | 0.54 (0.53–0.57) | 0.25 (0.24–0.26) | 1.2 | 5 |
| odt | go-fast-all | 0.91 (0.90–0.92) | 0.27 (0.26–0.27) | 1.7 | 5 |
| odt | odfpy | 26.04 (25.23–26.78) | 14.86 (14.65–14.98) | 35.7 | 5 |
| odt | pandoc | 94.28 (94.23–94.37) | 61.15 (60.62–62.21) | 142.8 | 5 |
| pdf | go-fast-text | 4.78 (4.65–4.80) | 0.55 (0.54–0.60) | 9.5 | 5 |
| pdf | go-fast | 5.03 (4.97–5.11) | 0.59 (0.56–0.62) | 9.9 | 5 |
| pdf | pypdfium2 | 11.58 (11.57–11.60) | 1.12 (1.06–1.17) | 23.2 | 5 |
| pdf | pymupdf | 12.50 (12.49–12.52) | 1.28 (1.13–1.36) | 25.5 | 5 |
| pdf | pdftotext | 20.12 (20.08–20.19) | 1.81 (1.74–2.06) | 34.6 | 5 |
| pdf | kreuzberg | 25.12 (25.06–25.25) | 2.65 (2.50–2.68) | 47.1 | 5 |
| pdf | go-fast-all | 40.74 (40.41–40.82) | 3.65 (3.63–4.59) | 71.3 | 5 |
| pdf | pypdf | 165.04 (164.66–165.53) | 15.98 (14.08–16.47) | 292.8 | 5 |
| pdf | pdfplumber | 408.73 (403.09–410.79) | 39.99 (38.60–44.77) | 772.4 | 5 |
| pdf | markitdown | 512.22 (504.79–516.37) | 49.79 (49.08–53.32) | 983.9 | 5 |
| pdf | pymupdf4llm | – | 662.97 (644.76–664.14) | 15803.3 | 3 |
| ppt | kreuzberg | 0.17 (0.16–0.17) | 0.06 (0.05–0.07) | 2.6 | 5 |
| ppt | go-fast | 0.33 (0.33–0.35) | 0.08 (0.07–0.08) | 0.9 | 5 |
| ppt | go-fast-text | 0.32 (0.32–0.34) | 0.08 (0.07–0.08) | 0.9 | 5 |
| ppt | go-fast-all | 0.95 (0.92–0.96) | 0.21 (0.21–0.23) | 2.1 | 5 |
| pptx | go-fast-text | 0.60 (0.58–0.60) | 0.10 (0.10–0.10) | 1.5 | 5 |
| pptx | go-fast | 0.62 (0.60–0.62) | 0.10 (0.10–0.11) | 1.5 | 5 |
| pptx | kreuzberg | 0.52 (0.50–0.53) | 0.11 (0.10–0.11) | 3.9 | 5 |
| pptx | python_pptx | 2.15 (2.14–2.16) | 0.26 (0.22–0.32) | 8.5 | 5 |
| pptx | go-fast-all | 2.34 (2.33–2.36) | 0.34 (0.30–0.36) | 4.9 | 5 |
| pptx | markitdown | 6.38 (6.33–6.42) | 0.80 (0.61–0.82) | 29.5 | 5 |
| rtf | go-fast-text | 0.47 (0.46–0.48) | 0.11 (0.11–0.12) | 1.1 | 5 |
| rtf | go-fast-all | 0.60 (0.60–0.62) | 0.19 (0.18–0.20) | 1.3 | 5 |
| rtf | go-fast | 0.58 (0.57–0.59) | 0.21 (0.20–0.22) | 1.3 | 5 |
| rtf | striprtf | 9.80 (9.58–9.84) | 1.12 (1.00–1.18) | 18.1 | 5 |
| rtf | pandoc | 59.19 (59.01–59.25) | 9.04 (8.36–9.09) | 163.6 | 5 |
| rtf | kreuzberg | 12.70 (12.21–14.67) | 9.73 (9.61–10.63) | 16.0 | 5 |
| xls | go-fast-text | 0.28 (0.27–0.28) | 0.07 (0.07–0.08) | 0.7 | 5 |
| xls | go-fast-all | 0.33 (0.32–0.34) | 0.08 (0.08–0.09) | 0.8 | 5 |
| xls | go-fast | 0.31 (0.30–0.32) | 0.08 (0.08–0.09) | 0.8 | 5 |
| xls | calamine | 0.31 (0.31–0.31) | 0.09 (0.08–0.10) | 1.7 | 5 |
| xls | xlrd | 1.22 (1.21–1.24) | 0.19 (0.19–0.27) | 3.5 | 5 |
| xls | kreuzberg | 1.18 (1.18–1.21) | 0.20 (0.20–0.22) | 4.2 | 5 |
| xlsx | go-fast-text | 1.66 (1.65–1.71) | 0.28 (0.27–0.33) | 3.5 | 5 |
| xlsx | go-fast-all | 1.82 (1.77–1.85) | 0.30 (0.29–0.33) | 3.8 | 5 |
| xlsx | go-fast | 1.74 (1.73–1.76) | 0.31 (0.30–0.35) | 3.7 | 5 |
| xlsx | kreuzberg | 8.22 (8.16–8.39) | 1.94 (1.87–2.06) | 16.0 | 5 |
| xlsx | openpyxl | 24.34 (24.19–24.44) | 2.71 (2.43–2.76) | 42.7 | 5 |
| xlsx | calamine | 8.18 (8.16–8.59) | 3.18 (3.15–3.37) | 11.9 | 5 |
| xlsx | markitdown | 216.33 (209.71–216.97) | 25.15 (23.62–26.18) | 339.3 | 5 |
| xml | lxml_text | 0.27 (0.26–0.27) | 0.09 (0.08–0.10) | 1.9 | 5 |
| xml | go-fast-text | 0.53 (0.49–0.54) | 0.16 (0.15–0.16) | 1.6 | 5 |
| xml | go-fast | 0.58 (0.57–0.59) | 0.17 (0.17–0.18) | 1.7 | 5 |
| xml | go-fast-all | 0.81 (0.75–0.81) | 0.20 (0.20–0.20) | 2.3 | 5 |
| xml | kreuzberg | 1.60 (1.59–1.61) | 0.33 (0.30–0.34) | 4.6 | 5 |

## Words counted as often as they appear

Not in the tables above: how much of each word's repetition a tool gives. go-fast is ahead or level but for Word files, 93.2 beside 97.6 of kreuzberg and
94.4 of python_docx. On the open files of round 1 the difference is the text of merged table cells, which those two repeat for every
cell merged and go-fast gives once: 99.8 beside 99.4 in the files without merged cells and text boxes, 79.4 beside 99.7 in those with merged cells.
