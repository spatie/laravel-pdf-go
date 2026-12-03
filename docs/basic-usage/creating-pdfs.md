---
title: Creating PDFs
weight: 1
---

You can create a PDF from a view by calling `View`. You can pass data to the view as the second argument:

```go
func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).View("pdf.invoice", map[string]any{"Number": 42}).
        Save(ctx, "invoice.pdf")
}
```

View names use dots for nested directories. For example, `resources/views/pdf/invoice.html` is `pdf.invoice`, not `pdf/invoice`.

To generate a PDF from HTML, use `HTML`:

```go
func saveHTML(ctx context.Context) error {
    return pdf.From(ctx).HTML("<h1>Hello world</h1>").Save(ctx, "hello.pdf")
}
```

Use `Bytes(ctx)` to get the PDF contents as bytes, or `Base64(ctx)` for base64-encoded contents. `Save` returns an error and requires the destination directory to exist.

## Using JavaScript

Browsershot, Chrome, Gotenberg and Cloudflare can render JavaScript in your views. WeasyPrint and DOMPDF do not execute JavaScript. For charts or data loaded asynchronously, see [waiting for readiness](../advanced-usage/waiting-for-readiness.md).

For example, this view displays `hello` in the resulting PDF:

```html
<div id="target"></div>
<script>
    document.getElementById('target').innerHTML = 'hello'
</script>
```
