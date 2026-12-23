- **A spreadsheet's numbers have every digit the file stores, and `-rounded`
  gives them as the cells show them.** A cell of 840.582 that shows 841 was
  `841` in Markdown, HTML and text, and in the JSON without `-cells`; it is
  now `840.582`, and `29.536178%` in a cell that shows 29.54%. It is so in
  `.xlsx`, `.xls` and `.ods` files, and in charts.
  - The Python package has `rounded=True`, the npm package `rounded: true`.
