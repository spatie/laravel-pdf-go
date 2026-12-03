---
title: Formatting PDFs
weight: 3
---

There are various options to customize the output of your PDFs. You can change the page size, orientation, margins and much more.

## Setting a header and footer

Use `HeaderView` and `FooterView` for application templates, or `HeaderHTML` and `FooterHTML` for HTML strings:

```go
b := pdf.From(ctx).View("pdf.invoice", invoice).
    HeaderView("pdf.header", company).
    FooterHTML(`<div style="font-size:10px">Page <span class="pageNumber"></span> of <span class="totalPages"></span></div>`).
    Margins(20, 12, 20, 12, pdf.Millimeter)
```

The `pageNumber` and `totalPages` template functions display the current page number and total number of pages. Headers and footers need their own styles, including a font size, and enough page margin. See your driver's page for its header and footer support.

### Display images in headers and footers

To display an image in a header or footer, use `{{inlinedImage "/absolute/path/logo.png"}}` in your view. This inlines the image so the browser can display it without a separate request.

### Header and footer caveats

Chromium renders headers and footers in a separate document. This applies to Chrome, Browsershot, Gotenberg and Cloudflare.

Set a font size explicitly. The default is very small, so text may be nearly invisible without your own `font-size`.

Headers and footers span the full page width. The main content's left and right margins do not apply to them. Add matching horizontal padding to align them with your content. Avoid `width: 100%`, which can overflow the page.

Make room for the header and footer with top and bottom margins. Chromium does not enlarge these margins to fit their content.

## Page orientation

Call `Landscape()`, `Portrait()` or `Orientation(pdf.Landscape)`.

## Paper format

```go
b.Format(pdf.A4)
```

Available formats are Letter, Legal, Tabloid, Ledger and A0 through A6.

## Paper size

```go
b.PaperSize(210, 297, pdf.Millimeter)
```

A custom size takes precedence over a named format. Units are `Millimeter`, `Centimeter`, `Inch`, `Pixel` and `Point`.

## Page margins

```go
b.Margins(10, 12, 14, 16, pdf.Millimeter)
```

The margins are given in top, right, bottom, left order.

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

You can set the title, author, subject, keywords, creator and creation date. `CreationDate` uses PDF date syntax.

## Conditional formatting

```go
b.When(wideTable, func(b *pdf.Builder) { b.Landscape() })
```

Use `Apply` for a reusable function that configures a builder. It replaces dynamic PHP macros with a typed Go function.

## Debugging

Use `request, err := b.RenderRequest(ctx)` to inspect the rendered HTML, header, footer and options without generating a PDF.

## Background color

Browser drivers print backgrounds by default. Add a background with CSS in your template. A full-page background may need zero margins and an inner content wrapper for spacing.
