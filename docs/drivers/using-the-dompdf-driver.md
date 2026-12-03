---
title: Using the DOMPDF driver
weight: 4
---

DOMPDF generates simpler documents with CSS 2.1 and some CSS 3 support. The Go driver embeds a small PHP bridge, not a replacement implementation of DOMPDF.

## Getting started

Install PHP and `dompdf/dompdf` with Composer. Set `LARAVEL_PDF_DRIVER=dompdf` and `LARAVEL_PDF_DOMPDF_AUTOLOAD` to your application's absolute Composer autoloader path.

## Supported options

Paper format, custom size, margins, orientation and header/footer HTML are supported. The default format is A4. Metadata and encryption work through the Go post-processing pipeline.

## Configuration

```go
pdf.New(func(c *pdf.Config) {
    c.DOMPDF.Autoload = "/app/vendor/autoload.php"
    c.DOMPDF.Chroot = "/app/resources"
    c.DOMPDF.FontDir = "/app/storage/fonts"
    c.DOMPDF.FontCache = "/app/storage/font-cache"
    c.DOMPDF.RemoteEnabled = false
})
```

You can also set the PHP executable and timeout. Font and cache directories must be writable by the application. Keep local access restricted and only enable remote assets when needed.

## Using DOMPDF for specific PDFs only

Call `Driver("dompdf")` on that builder.

## How margins work

Margins are injected with `@page` CSS. Your own stylesheet may affect the result, so check the rendered document rather than assuming browser defaults apply.

## How headers and footers work

DOMPDF receives normal header and footer blocks in the document flow. They are not automatically repeated browser templates, and `pageNumber` and `totalPages` spans are not replaced. Use DOMPDF-specific CSS or a custom driver when you need its canvas features.

## Limitations

DOMPDF does not run JavaScript or support browser grid/flexbox layouts. Readiness, scale, ranges, tags and outline options are rejected with `ErrUnsupported`. Other drivers do not require PHP.
