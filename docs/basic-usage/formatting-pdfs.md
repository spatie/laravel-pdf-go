---
title: Formatting PDFs
weight: 3
---

## Setting a header and footer

Use `HeaderView` and `FooterView` for application templates, or `HeaderHTML` and `FooterHTML` for HTML strings:

```go
b := pdf.From(ctx).View("pdf.invoice", invoice).
    HeaderView("pdf.header", company).
    FooterHTML(`<div style="font-size:10px">Page <span class="pageNumber"></span> of <span class="totalPages"></span></div>`).
    Margins(20, 12, 20, 12, pdf.Millimeter)
```

The `pageNumber` and `totalPages` template functions produce those spans. Browser headers and footers have separate styles from the body. Give them an explicit font size and enough page margin. DOMPDF inserts header and footer blocks into the document flow, rather than repeating browser-style templates. WeasyPrint uses running elements in page margin boxes.

### Display images in headers and footers

Use `{{inlinedImage "/absolute/path/logo.png"}}` in a view. It returns a complete image element with a data URI, not just the URI. The Go function `pdf.InlinedImage(ctx, pathOrURL, client)` accepts an optional HTTP client. Only pass trusted paths and URLs. Images are limited to 16 MiB.

## Page orientation

Call `Landscape()`, `Portrait()` or `Orientation(pdf.Landscape)`.

## Paper format

```go
b.Format(pdf.A4)
```

Available formats are Letter, Legal, Tabloid, Ledger and A0 through A6. String values such as `pdf.Format("a4")` also work. Unknown formats return `ErrInvalid` at render time.

## Paper size

```go
b.PaperSize(210, 297, pdf.Millimeter)
```

A custom size takes precedence over a named format. Units are `Millimeter`, `Centimeter`, `Inch`, `Pixel` and `Point`.

## Page margins

```go
b.Margins(10, 12, 14, 16, pdf.Millimeter)
```

Margins are top, right, bottom and left. Negative margins and non-finite sizes return `ErrInvalid`.

## Scale

`b.Scale(0.8)` scales browser output. Values must be between 0.1 and 2. The zero value leaves the engine default unchanged. WeasyPrint and DOMPDF reject explicit scale options.

## Page ranges

`b.PageRanges("1-3, 5")` selects browser pages. WeasyPrint and DOMPDF reject page ranges instead of silently ignoring them.

## Tagged PDF

Call `Tagged()` for accessible browser output. WeasyPrint passes `--pdf-tags` to the installed binary. DOMPDF rejects this option. Tags alone do not make a document accessible. Its headings, reading order and alternative text still need checking.

## Document outline

Call `DocumentOutline()` to request a browser-generated outline. WeasyPrint uses its own heading-based bookmarks. DOMPDF rejects this option.

## PDF metadata

```go
b.Meta(pdf.Metadata{
    Title: "Invoice 42",
    Author: "Spatie",
    Subject: "December invoice",
    Keywords: "invoice, December",
    Creator: "Billing application",
    CreationDate: "D:20261202120000Z",
})
```

Metadata is written after rendering and before encryption for every driver. Text supports Unicode. Empty fields leave existing engine metadata untouched. `CreationDate` uses PDF date syntax. `Meta` replaces the builder's previous metadata value.

## Conditional formatting

```go
b.When(wideTable, func(b *pdf.Builder) { b.Landscape() })
```

Use `Apply` for a reusable function that configures a builder. It replaces dynamic PHP macros with a typed Go function.

## Debugging

`request, err := b.RenderRequest(ctx)` returns rendered body, header, footer and options without launching a renderer. The request owns its options, so changing its paper size or margins does not change the builder or a later queued job. Do not log it when it contains personal data. Use `errors.Is(err, pdf.ErrInvalid)` and `errors.Is(err, pdf.ErrUnsupported)` for input and capability failures.

## Background color

Browser drivers print backgrounds by default. Add a background with CSS in your template. A full-page background may need zero margins and an inner content wrapper for spacing.
