---
title: Waiting for readiness
weight: 5
---

If your PDF relies on JavaScript, the page can finish loading before its charts or data are ready. Tell the renderer what to wait for instead of using a fixed delay.

## Signalling readiness from your view

```html
<script>
async function preparePDF() {
    await renderCharts()
    await document.fonts.ready
    window.pdfReady = true
}
preparePDF()
</script>
```

## Waiting for the flag

```go
func saveReport(ctx context.Context) error {
    return pdf.From(ctx).View("pdf.report", nil).
        WaitUntilReady("", 30*time.Second).Save(ctx, "report.pdf")
}
```

An empty expression waits for `window.pdfReady === true`.

## Using a custom expression

```go
func saveCharts(ctx context.Context) error {
    return pdf.From(ctx).View("pdf.report", nil).
        WaitUntilReady("document.querySelectorAll('.chart-ready').length === 3", 10*time.Second).
        Save(ctx, "report.pdf")
}
```

Only use expressions supplied by your application. They execute JavaScript with the page's permissions.

## Setting a timeout

By default the renderer waits up to 30 seconds. Pass a Go duration as the second argument to change this. A document that never becomes ready returns an error. For Gotenberg, the timeout applies to the entire conversion request.

## Driver support

Browsershot, Chrome and Gotenberg support readiness. Cloudflare, WeasyPrint and DOMPDF reject it with `ErrUnsupported`. Custom drivers can implement `SupportsReadiness() bool` alongside `pdf.Driver`.
