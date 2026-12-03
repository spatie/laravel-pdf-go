---
title: Creating PDFs
weight: 1
---

You can create a PDF from a view by calling `View` on the factory. Laravel owns view discovery and template rendering. Use the same view name and data you would pass to Laravel's `view.Render`.

```go
func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).View("pdf.invoice", map[string]any{"Number": 42}).
        Save(ctx, "invoice.pdf")
}
```

View names use dots for nested directories. For example, `resources/views/pdf/invoice.html` is `pdf.invoice`, not `pdf/invoice`.

To generate a PDF from HTML, use `HTML`:

```go
return pdf.From(ctx).HTML("<h1>Hello world</h1>").Save(ctx, "hello.pdf")
```

`Save` returns an error, not a builder. The destination directory must exist. Without `Disk`, it writes a local file with mode 0600. Use `Bytes(ctx)` for a `[]byte` result, or `Base64(ctx)` for base64-encoded PDF contents.

## Using JavaScript

Browsershot, Chrome, Gotenberg and Cloudflare render in a browser. WeasyPrint and DOMPDF do not execute JavaScript. If your view fills charts or data asynchronously, use [waiting for readiness](../advanced-usage/waiting-for-readiness.md) with a supported driver instead of assuming page load means the document is complete.

Use absolute URLs or inline assets. HTML has no application URL as its base by default. Never interpolate untrusted HTML or JavaScript directly into a document.
