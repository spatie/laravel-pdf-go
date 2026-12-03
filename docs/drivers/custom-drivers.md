---
title: Custom drivers
weight: 7
---

You can add your own rendering backend by implementing `pdf.Driver`.

## Creating a driver

```go
type Driver interface {
    Generate(context.Context, pdf.Request) ([]byte, error)
    Identity() string
}
```

`Request` contains the rendered HTML, header, footer and formatting options. Return PDF bytes or an error. The driver's identity must change whenever configuration that affects its output changes. Do not include credentials in it.

For a function-based implementation, use `pdf.DriverFunc{Name: "renderer-v1", Render: render}`. To support readiness, implement `SupportsReadiness() bool` or set `DriverFunc.Readiness` and actually evaluate the request's readiness expression.

## Registering a driver

```go
pdf.New(func(c *pdf.Config) {
    c.Drivers = map[string]pdf.Driver{"custom": MyDriver{}}
    c.Driver = "custom"
})
```

Entries override bundled driver names too. Implementations must be safe for concurrent use when the application generates PDFs concurrently.

## Using the driver

Call `Driver("custom")` for a configured named driver, or `SetDriver(instance)` for one synchronous document. Queued jobs require named drivers so workers can resolve the same configuration. The package's save, disk, response, attachment, cache, metadata and encryption pipeline works with custom drivers.

## Community drivers

If you publish a driver, open a discussion with its repository and supported capabilities so others can find it.
