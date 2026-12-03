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

The factory calls this function on each new builder. A document can then override any setting. Configuration belongs to one application instead of PHP's static default builder. Keep the function safe for concurrent calls and do not retain its builder.

Builders are mutable and must not be shared between goroutines. Create a fresh one with `pdf.From(ctx).Builder()`, `HTML` or `View` for each document. A factory is safe for concurrent use when its configured adapters and hooks are.
