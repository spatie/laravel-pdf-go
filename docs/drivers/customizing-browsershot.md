---
title: Customizing Browsershot
weight: 2
---

The default driver uses [Browsershot Go](https://github.com/spatie/browsershot-go). You can customize its process configuration globally or the browser builder for one PDF.

## Configuration-based customization

`Config.Browsershot` configures the Node binary, npm binary, Chrome path, Node modules path, include path, custom runner script, temporary directory, option-file writing, sandbox and timeout. These correspond to the PHP driver's process configuration. The embedded Node runner is used unless you select a custom one.

```go
pdf.New(func(c *pdf.Config) {
    c.Browsershot.NodeBinary = "/usr/local/bin/node"
    c.Browsershot.ChromePath = "/usr/bin/chromium"
    c.Browsershot.NodeModulesPath = "/app/node_modules"
    c.Browsershot.Timeout = time.Minute
})
```

Environment settings use the same `LARAVEL_PDF_` names as PHP. A custom path should be absolute. Install Puppeteer where the configured Node process can resolve it. Browsershot needs Node 22.12+, Puppeteer 23+ and Chrome, not a PHP runtime.

## Per-PDF customization

Use `WithBrowsershot` with a function taking `*browsershot.Browsershot`. It receives a fresh builder with the document's HTML and PDF options already applied. Your callback can override options, use a remote browser or supply a custom runner.

```go
import browsershot "github.com/spatie/browsershot-go"

func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).HTML("<h1>Invoice</h1>").
        WithBrowsershot(func(b *browsershot.Browsershot) {
            b.SetContentURL("https://example.com").WaitUntilNetworkIdle()
        }).Save(ctx, "invoice.pdf")
}
```

Callbacks cannot be serialized. They are rejected by queued generation. For caching, supply an explicit key that changes when the callback's behavior changes. See [caching PDFs](../advanced-usage/caching-pdfs.md).

`WithBrowsershot` returns an unsupported-option error if the selected driver is not `BrowsershotDriver`. Supplied HTML blocks local file access by default. Use Browsershot's `AllowLocalFileAccess` only for trusted documents.

## Advanced Browsershot configuration

You can also use `WithBrowsershot` to allow trusted local assets or change Chrome options. Only enable `AllowLocalFileAccess` for HTML you trust.

To apply these settings to all PDFs, set `Config.Browsershot.Customize`. For caching or queuing, also set `ConfigurationKey` to a value that changes when the callback's output changes. Configure the same callback and key on your workers.

## Testing your Browsershot configuration

Use a custom Browsershot runner to inspect the exported `Command` without starting Chrome. See [testing PDFs](../basic-usage/testing-pdfs.md) for testing document input with a fake driver.
