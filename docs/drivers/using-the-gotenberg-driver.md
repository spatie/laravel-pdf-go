---
title: Using the Gotenberg driver
weight: 5
---

The Gotenberg driver uses [Gotenberg](https://gotenberg.dev), an open-source, Docker-based API for converting documents to PDF. It runs as a standalone service using headless Chromium.

This is a good choice when you want to offload PDF generation to a separate service.

## Getting started

Set `LARAVEL_PDF_DRIVER=gotenberg` and `GOTENBERG_URL` to your instance. Optional `GOTENBERG_USERNAME` and `GOTENBERG_PASSWORD` enable Basic authentication.

```go
func saveInvoice(ctx context.Context, invoice any) error {
    return pdf.From(ctx).View("pdf.invoice", invoice).Format(pdf.A4).Save(ctx, "invoice.pdf")
}
```

## Supported options

The driver supports paper format, custom size, margins, orientation, scale, page ranges, tagged PDFs, document outlines, headers and footers. You can also wait for a JavaScript readiness signal before capturing the PDF.

## Waiting for readiness

Use `WaitUntilReady(expression, timeout)`. The expression is sent as `waitForExpression`. The timeout bounds the complete HTTP conversion request. Gotenberg's own API timeout also applies.

## Headers and footers

Use `HeaderHTML`, `FooterHTML`, `HeaderView` and `FooterView`. Like Chrome, Gotenberg's header and footer styles are isolated from body styles. Inline styles and images, set a font size and reserve enough page margin. All assets must be reachable by the Gotenberg service, not just the Go application.
