---
title: Responding with PDFs
weight: 2
---

You can return a PDF from a handler by calling `Response`. By default, the browser displays it inline as `document.pdf`.

```go
func Show(r *web.Request) *web.Response {
    return pdf.From(r).View("pdf/invoice", invoice).
        Name("invoice.pdf").Response(r)
}
```

To force a download, use `Download("invoice.pdf")`. To explicitly display it inline, use `Inline("invoice.pdf")`. `Name` adds the `.pdf` extension if it is missing. Names are encoded with Go's MIME formatter rather than interpolated into the response header.

You can add or override headers:

```go
return pdf.From(r).HTML("<h1>Invoice</h1>").
    Download("invoice").
    Headers(http.Header{"Cache-Control": {"private, no-store"}}).
    Response(r)
```

`Response` returns Laravel's `web.Fail(err)` when generation fails. Explicit `Content-Type` and `Content-Disposition` headers take precedence over the generated defaults.
