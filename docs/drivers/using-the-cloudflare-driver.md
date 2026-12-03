---
title: Using the Cloudflare driver
weight: 3
---

The Cloudflare driver uses [Cloudflare's Browser Run API](https://developers.cloudflare.com/browser-run/) to generate PDFs. Unlike Browsershot, it does not require Node.js or Chrome on your server. It makes an HTTP call to Cloudflare, which renders your HTML and returns a PDF.

## Getting started

Create a Cloudflare account and an account API token with Browser Run read and edit permissions. Set `LARAVEL_PDF_DRIVER=cloudflare`, `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_API_TOKEN` in your environment. Your existing PDF code will now use Cloudflare:

```go
func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).HTML("<h1>Invoice</h1>").Format(pdf.A4).Save(ctx, "invoice.pdf")
}
```

## Supported options

The driver supports paper format, custom size, margins, orientation, scale, page ranges, tagged PDFs, document outlines and header/footer templates. Metadata and encryption are also supported.

## Using Cloudflare for specific PDFs only

Call `Driver("cloudflare")` before output. Its configuration is still read from `Config.Cloudflare`.

## Limits

Cloudflare account quotas and plan limits apply. Check the [Browser Run limits](https://developers.cloudflare.com/browser-run/limits/) for current details.

## Limitations

Readiness expressions are unsupported and return `ErrUnsupported`. The renderer must be able to reach all remote assets. Sending HTML to Cloudflare sends its contents and resource URLs to a third party. Review that choice for sensitive documents.
