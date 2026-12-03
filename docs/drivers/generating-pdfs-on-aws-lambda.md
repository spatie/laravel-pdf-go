---
title: Generating PDFs on AWS Lambda
weight: 5
---

Generating PDFs locally can be resource intensive. If you generate a lot of PDFs or cannot install a browser on your server, you can run the renderer on AWS Lambda.

PHP uses Hammerstone Sidecar and sidecar-browsershot for this. Those packages execute PHP-specific deployments and do not provide a Go runtime integration. This Go package does not silently deploy a Lambda function or pretend that `OnLambda` is available.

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

`invokePDFLambda` is your application's function with signature `func(context.Context, pdf.Request) ([]byte, error)`. It should authenticate with the AWS SDK, serialize the request in a protocol your function understands, decode the returned PDF and propagate errors and cancellation. The package does not assume Sidecar's PHP payload format. Change the driver's identity when the deployed renderer or its configuration changes.

Use it for one PDF:

```go
err := pdf.From(ctx).View("pdf.invoice", invoice).
    Driver("lambda").Save(ctx, "invoice.pdf")
```

Set `Config.Driver = "lambda"` to use it by default. Named custom drivers also work in queued jobs, with the same configuration on producers and workers. If the remote renderer evaluates readiness expressions, set `DriverFunc.Readiness = true` and implement that contract in the function.

Alternatively, use a Browsershot custom runner to move its execution to your chosen service. Keep cloud credentials in the application's credential provider, not in HTML, options or queue payloads. Gotenberg and Cloudflare are bundled alternatives when you want remote rendering without maintaining a Lambda deployment.
