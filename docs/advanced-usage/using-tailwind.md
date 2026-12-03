---
title: Using Tailwind
weight: 2
---

You can use Tailwind to style your PDFs. Use one of the browser drivers for grid, flexbox and other modern CSS features.

Build the stylesheet with your application's Tailwind pipeline and inline the resulting CSS, or reference an absolute asset URL reachable by the renderer. For reliable server-side output, prefer compiled CSS over a development CDN script. WeasyPrint and DOMPDF have different CSS support and do not run Tailwind's JavaScript.

Save an application view such as `resources/views/pdf/invoice.html`:

```html
<!doctype html>
<html lang="en">
<head>
    <title>Invoice {{.Number}}</title>
    <link rel="stylesheet" href="https://example.com/build/pdf.css">
</head>
<body class="p-8 text-gray-800">
    <div class="flex justify-between mb-8">
        <h1 class="text-2xl font-bold">Invoice {{.Number}}</h1>
        <p>{{.Customer}}</p>
    </div>
    <table class="w-full text-left">
        <tr><th>Description</th><th>Total</th></tr>
        <tr><td>{{.Description}}</td><td>{{.Total}}</td></tr>
    </table>
</body>
</html>
```

Render it from a handler:

```go
func DownloadInvoice(r *web.Request) *web.Response {
    return pdf.From(r).View("pdf.invoice", map[string]any{
        "Number": "1234",
        "Customer": "Grumpy Cat",
        "Description": "Development",
        "Total": "EUR 450.50",
    }).Format(pdf.A4).Download("invoice-1234.pdf").Response(r)
}
```

The renderer must be able to load the stylesheet and its fonts. Do not use a relative Vite development path that only works in a signed-in browser. For asynchronous charts, use [waiting for readiness](waiting-for-readiness.md).
