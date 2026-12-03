---
title: Using the WeasyPrint driver
weight: 5
---

The WeasyPrint driver uses [WeasyPrint](https://doc.courtbouillon.org/weasyprint/stable/), a Python-based tool with CSS Paged Media support. It is a good choice for repeating headers and footers, page counters and fine-grained page layout control.

Unlike the browser drivers, it does not use headless Chrome. It supports more modern CSS than DOMPDF without requiring a browser.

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

Headers and footers repeat on every page using CSS Paged Media. The driver wraps your content in running elements and places them in page margin boxes. The `pageNumber` and `totalPages` template functions use CSS counters. Set enough top and bottom margin for your content.

## Limitations

WeasyPrint does not execute JavaScript. Readiness, scale and ranges are rejected. Browser CSS features may behave differently or be unsupported. It uses its own heading-based bookmarks rather than the browser outline setting. The installed binary determines support for tagged PDFs.
