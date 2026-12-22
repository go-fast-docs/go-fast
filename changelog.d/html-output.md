- **`gofast` writes HTML**: `-format html`, for every format it reads. One document is a page; several that go to one output are one
  page; with `-dir` each has a page of its own. It has what the Markdown has, and merged cells, underlining, the numbers of a list
  and the places that links lead to (go-fast-core's README, HTML). `-fragment` writes an `<article>` in place of a page.
  Drawings of Windows (WMF, EMF) are SVG in it with `-images files` or `data`.
  - The Python package has `format="html"` and `fragment=True`, and the npm package `format: 'html'` and `fragment: true`.
