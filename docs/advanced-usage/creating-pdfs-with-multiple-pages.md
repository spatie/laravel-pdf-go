---
title: Creating PDFs with multiple pages
weight: 1
---

When your content is longer than one page, the renderer creates additional pages automatically. You can also control page breaks yourself.

## Setting a page break

The package registers `pageBreak` as a view function:

```html
<h1>First page</h1>
{{pageBreak}}
<h1>Second page</h1>
```

It produces a block with `page-break-after: always`. For a section that should stay together, use CSS such as `break-inside: avoid`. Renderers differ in how they split tables and oversized elements, so check representative documents in the chosen engine.

## Adding page numbers

Use the `pageNumber` and `totalPages` functions in a header or footer view:

```html
<div style="font-size:10px">Page {{pageNumber}} of {{totalPages}}</div>
```

Browsers fill these spans in header and footer templates. WeasyPrint uses CSS counters. DOMPDF does not replace these spans with page numbers. Give browser headers and footers sufficient page margin and their own styles.
