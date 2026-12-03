---
title: Using the WeasyPrint driver
weight: 5
---

The WeasyPrint driver runs the Python-based WeasyPrint executable. It supports CSS Paged Media and does not need Node.js or a browser.

## Getting started

Install WeasyPrint for your operating system, then set `LARAVEL_PDF_DRIVER=weasyprint`. The executable defaults to `weasyprint` on PATH.

## Supported options

Paper format, size, margins, orientation, headers and footers use CSS. `Tagged()` adds the binary's `--pdf-tags` flag. Metadata and encryption run in Go afterward.

## Configuration

```go
pdf.New(func(c *pdf.Config) {
    c.WeasyPrint.Binary = "/usr/local/bin/weasyprint"
    c.WeasyPrint.Timeout = time.Minute
    c.WeasyPrint.Arguments = []string{"--media-type", "print"}
})
```

Arguments come from trusted configuration and are never passed through a shell. They are applied before the package's stylesheet and standard input/output arguments.

## Using WeasyPrint for specific PDFs only

Call `Driver("weasyprint")` on that builder.

## How headers and footers work

The package inserts running elements named `pdfHeader` and `pdfFooter` into the body, then places them in `@top-left` and `@bottom-left` page margin boxes. Page-number spans use CSS counters. Set enough top and bottom margin for these elements.

## Limitations

WeasyPrint does not execute JavaScript. Readiness, scale and ranges are rejected. Browser CSS features may behave differently or be unsupported. It uses its own heading-based bookmarks rather than the browser outline setting. The installed binary determines support for tagged PDFs.
