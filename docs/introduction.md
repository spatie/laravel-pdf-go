---
title: Introduction
weight: 1
---

This package provides a simple way to create PDFs in Laravel Go apps. It uses a driver-based architecture, so you can choose between different PDF generation backends:

- Browsershot, the default, uses [Browsershot Go](https://github.com/spatie/browsershot-go) to generate PDFs with Chromium.
- Gotenberg uses [Gotenberg](https://gotenberg.dev), a Docker-based API with headless Chromium.
- Cloudflare uses [Cloudflare's Browser Run API](https://developers.cloudflare.com/browser-run/) with a simple HTTP call.
- WeasyPrint runs the [WeasyPrint](https://doc.courtbouillon.org/weasyprint/stable/) binary, with CSS Paged Media support.
- DOMPDF calls [dompdf/dompdf](https://github.com/dompdf/dompdf) through an embedded PHP bridge. This driver still requires PHP and a Composer autoloader.
- Chrome talks directly to a local Chrome or Chromium executable through the DevTools protocol.

The browser drivers support modern CSS features like grid and flexbox, including compiled Tailwind styles. WeasyPrint supports CSS Paged Media and repeating headers and footers. DOMPDF supports CSS 2.1 and some CSS 3 properties for simpler documents.

Here's a quick example:

```go
func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).
        View("pdf.invoice", map[string]any{"Number": 42}).
        Format(pdf.A4).
        Save(ctx, "invoice.pdf")
}
```

This renders the application's view with the given data and saves it as a PDF. Import `context` and `pdf "github.com/spatie/laravel-pdf-go"`. Return errors to the caller rather than logging and exiting inside application code.

You can also return the PDF from a handler:

```go
func DownloadInvoice(r *web.Request) *web.Response {
    return pdf.From(r).View("pdf.invoice", invoice).
        Download("invoice.pdf").Response(r)
}
```

Or queue generation for background processing:

```go
id, err := pdf.From(ctx).View("pdf.invoice", invoice).
    Disk("private").SaveQueued(ctx, "invoices/42.pdf")
```

Drivers, defaults, cache, encryption and job construction are customizable. There are no package-owned database models or profile classes. Go uses explicit application registration rather than PHP facades or auto-discovery. See [installation and setup](installation-setup.md) and [testing PDFs](basic-usage/testing-pdfs.md).
