---
title: Using the Cloudflare driver
weight: 3
---

The Cloudflare driver generates PDFs with Cloudflare's hosted browser. No browser or Node.js installation is needed on your application server.

## Getting started

Set `LARAVEL_PDF_DRIVER=cloudflare`, `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_API_TOKEN`, then use the builder normally:

```go
err := pdf.From(ctx).HTML("<h1>Invoice</h1>").Format(pdf.A4).Save(ctx, "invoice.pdf")
```

## Supported options

The driver sends paper format, custom size, margins, orientation, scale, ranges, tags, outline and header/footer templates. Custom dimensions are injected as `@page` CSS with `preferCSSPageSize` because the API does not accept Puppeteer's width and height options directly. Metadata and encryption run locally afterward.

## Using Cloudflare for specific PDFs only

Call `Driver("cloudflare")` before output. Its configuration is still read from `Config.Cloudflare`.

## Limits

Cloudflare account quotas, request timeouts and plan limits apply. HTTP responses larger than 64 MiB are rejected by the bundled HTTP drivers. Supply a custom driver for a different transfer strategy.

## Limitations

Readiness expressions are unsupported and return `ErrUnsupported`. The renderer must be able to reach all remote assets. Sending HTML to Cloudflare sends its contents and resource URLs to a third party. Review that choice for sensitive documents.
