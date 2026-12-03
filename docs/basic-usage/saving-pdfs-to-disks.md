---
title: Saving PDFs to disks
weight: 4
---

You can save a PDF to any disk configured in your Laravel Go application:

```go
err := pdf.From(ctx).View("pdf.invoice", invoice).
    Disk("s3").Save(ctx, "invoices/42.pdf")
```

`Disk` takes the Laravel disk name, not a filesystem path. Without it, `Save` writes to the local filesystem. It does not create local parent directories.

Laravel Go configures visibility through its disk or bucket adapter. Unlike PHP's `disk(name, visibility)`, this package does not accept a per-file visibility flag. Use separate public and private disks or your storage provider's policy. Keep invoices on private storage unless they are intended to be public.
