---
title: Generating PDFs on AWS Lambda
weight: 5
---

Generating PDFs locally can be resource intensive. If you generate a lot of PDFs or cannot install a browser on your server, you can run the renderer on AWS Lambda.

The PHP package uses Hammerstone Sidecar and sidecar-browsershot. Those packages do not provide a Go integration, so Go applications use a custom driver instead.

Deploy your own rendering function and register a named driver that invokes it:

```go
pdf.New(func(c *pdf.Config) {
    c.Drivers = map[string]pdf.Driver{
        "lambda": pdf.DriverFunc{
            Name: "invoice-lambda-v1",
            Render: invokePDFLambda,
        },
    }
})
```

`invokePDFLambda` is your application's function with signature `func(context.Context, pdf.Request) ([]byte, error)`. Use the AWS SDK to call your function and return its PDF bytes. Change the driver's identity when your renderer or its configuration changes.

Use it for one PDF:

```go
func saveInvoice(ctx context.Context, invoice any) error {
    return pdf.From(ctx).View("pdf.invoice", invoice).
        Driver("lambda").Save(ctx, "invoice.pdf")
}
```

Set `Config.Driver = "lambda"` to generate all PDFs on Lambda by default. Configure the same driver on your queue workers if you use queued generation.
