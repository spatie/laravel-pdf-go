---
title: Queued PDF generation
weight: 6
---

Generating a PDF can be resource intensive. Use `SaveQueued` to move that work to a Laravel queue worker.

## Basic usage

```go
id, err := pdf.From(ctx).View("pdf/invoice", invoice).
    SaveQueued(ctx, "invoices/42.pdf")
```

Views render before dispatch. The job carries HTML, headers, footers, options, metadata, encryption and destination. Workers need the same named driver and encrypter configuration as producers. A mismatched identity fails explicitly rather than rendering with a different backend.

## Callbacks

Go does not serialize function closures. Use typed jobs in a native chain for success follow-up, and a custom job's `Failed(context.Context, error) error` method for failure handling:

```go
job, err := pdf.From(ctx).View("pdf/invoice", invoice).
    Disk("private").Job(ctx, "invoices/42.pdf")
if err != nil {
    return err
}
_, err = queue.NewChain(job, SendInvoice{InvoiceID: 42}).Dispatch(ctx)
```

Register `SendInvoice` with your application's registrar. It should use the same path and disk. A later job runs only after PDF generation succeeds.

## Queue configuration

```go
id, err := pdf.From(ctx).HTML("<h1>Invoice</h1>").
    SaveQueued(ctx, "invoice.pdf", queue.OnQueue("pdfs").Delay(time.Minute))
```

The optional `*queue.PendingDispatch` also supports Laravel's connection selection. Configure queue persistence and run workers using Laravel Go's queue documentation. Its default test queue runs synchronously unless you install a queue fake.

## Saving to a disk

Use `Disk("private")` before `SaveQueued`. A local path is relative to the worker, not the producer. Shared storage is usually a better destination when workers run on separate hosts.

## Customizing the job

Replace `Config.JobFactory`. The package registers the returned concrete type as well as using it during dispatch:

```go
type InvoicePDFJob struct {
    PDF pdf.GenerateJob `json:"pdf"`
}

func (j InvoicePDFJob) Handle(ctx context.Context) error {
    return j.PDF.Handle(ctx)
}

func (InvoicePDFJob) JobOptions() queue.Options {
    return queue.Options{Tries: 3, Timeout: 2 * time.Minute}
}

// In package configuration
c.JobFactory = func(j pdf.GenerateJob) any { return InvoicePDFJob{PDF: j} }
```

The factory must return the same serializable job type for every input, including the empty registration value. Put application-specific fields, retry policies, failure handling and pre/post work on that type.

## Limitations

Named drivers can be queued. Per-document driver instances, Browsershot callbacks and post-processors cannot be serialized and are rejected. Configure them globally through named drivers instead. Queue payloads can contain PDF passwords and personal data. Use a protected queue backend. Like PHP, queued generation bypasses render caching.

## Testing

Use `queuetest.New(client)` to record jobs. Query `queued.Pushed[pdf.GenerateJob]()` or your configured replacement type, then run `client.Attempt(job).AssertSucceeded()` to test the worker path. The package tests cover serialization, encryption, metadata, named storage and a replacement job type.
