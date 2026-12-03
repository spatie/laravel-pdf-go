---
title: Setting defaults
weight: 8
---

If you want to use the same settings for every PDF, set a defaults function during package registration:

```go
pdf.New(func(c *pdf.Config) {
    c.Defaults = func(b *pdf.Builder) {
        b.Format(pdf.A4).
            Margins(15, 12, 15, 12, pdf.Millimeter).
            FooterHTML(`<div style="font-size:10px">Spatie</div>`)
    }
})
```

These defaults are applied to every new PDF. You can still override them when creating an individual document.
