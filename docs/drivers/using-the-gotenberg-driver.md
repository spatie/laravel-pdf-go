---
title: Using the Gotenberg driver
weight: 5
---

The Gotenberg driver uses a running [Gotenberg](https://gotenberg.dev) instance to generate PDFs with Chromium.

## Getting started

Set `LARAVEL_PDF_DRIVER=gotenberg` and `GOTENBERG_URL` to your instance. Optional `GOTENBERG_USERNAME` and `GOTENBERG_PASSWORD` enable Basic authentication.

```go
err := pdf.From(ctx).View("pdf/invoice", invoice).Format(pdf.A4).Save(ctx, "invoice.pdf")
```

## Supported options

Format, custom size, margins, landscape, scale, page ranges, tags and outline are sent as multipart fields to `/forms/chromium/convert/html`. The driver uploads body, header and footer as named HTML files. Metadata and encryption run locally after generation. Inject `Config.Gotenberg.Client` for a custom transport, TLS settings or timeout.

## Waiting for readiness

Use `WaitUntilReady(expression, timeout)`. The expression is sent as `waitForExpression`. The timeout bounds the complete HTTP conversion request. Gotenberg's own API timeout also applies.

## Headers and footers

Use `HeaderHTML`, `FooterHTML`, `HeaderView` and `FooterView`. Like Chrome, Gotenberg's header and footer styles are isolated from body styles. Inline styles and images, set a font size and reserve enough page margin. All assets must be reachable by the Gotenberg service, not just the Go application.
