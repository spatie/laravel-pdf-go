---
title: Extending with Macros
weight: 4
---

PHP can add dynamic methods with macros. Go uses ordinary functions instead, so calls stay type-checked.

## Adding macros

Write a reusable function taking a builder:

```go
func InvoiceStyle(b *pdf.Builder) {
    b.Format(pdf.A4).
        Margins(20, 12, 20, 12, pdf.Millimeter).
        FooterHTML(`<div style="font-size:10px">Thank you for your business</div>`)
}
```

## Using macros

```go
err := pdf.From(ctx).View("pdf.invoice", invoice).
    Apply(InvoiceStyle).Save(ctx, "invoice.pdf")
```

`When(condition, fn)` applies a function conditionally. To use it for every document, call `InvoiceStyle` from `Config.Defaults`. For a new rendering backend, implement a [custom driver](../drivers/custom-drivers.md) instead.
