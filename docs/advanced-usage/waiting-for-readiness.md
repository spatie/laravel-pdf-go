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
b.WaitUntilReady("", 30*time.Second)
```

An empty expression means `window.pdfReady === true`. A zero timeout uses the driver's 30-second readiness default. Negative timeouts are invalid. The request context can impose a shorter deadline.

## Using a custom expression

```go
b.WaitUntilReady("document.querySelectorAll('.chart-ready').length === 3", 10*time.Second)
```

Only use expressions supplied by your application. They execute JavaScript with the page's permissions.

## Setting a timeout

A document that never becomes ready returns an error. Chrome's overall `Timeout` and HTTP client deadlines may end generation sooner than the readiness timeout. For Gotenberg, the readiness timeout bounds the entire conversion request, not only its JavaScript evaluation.

## Driver support

Browsershot, Chrome and Gotenberg support readiness. Cloudflare, WeasyPrint and DOMPDF reject it with `ErrUnsupported`. Custom drivers can implement `SupportsReadiness() bool` alongside `pdf.Driver`.
