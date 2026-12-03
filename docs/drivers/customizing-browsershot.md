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

err := pdf.From(ctx).HTML("<h1>Invoice</h1>").
    WithBrowsershot(func(b *browsershot.Browsershot) {
        b.SetContentURL("https://example.com").WaitUntilNetworkIdle()
    }).Save(ctx, "invoice.pdf")
```

Callbacks cannot be serialized. They are rejected by queued generation. For caching, supply an explicit key that changes when the callback's behavior changes. See [caching PDFs](../advanced-usage/caching-pdfs.md).

`WithBrowsershot` returns an unsupported-option error if the selected driver is not `BrowsershotDriver`. Supplied HTML blocks local file access by default. Use Browsershot's `AllowLocalFileAccess` only for trusted documents.

## Advanced Browsershot configuration

Use Browsershot's `SetOption` for raw Puppeteer options, `SetRemoteInstance` or `SetWSEndpoint` for a remote browser, and `WithRunner` for a different execution service. Remote connection failures can fall back to local Chrome unless you enable `ThrowOnRemoteConnectionError`.

Set `Config.Browsershot.Customize` for a global callback. When caching or queuing, also set `Config.Browsershot.ConfigurationKey` to a stable value that changes with every output-affecting change to the callback. Without that key, cached and queued generation return an error. Workers must configure the same callback and key as producers. Creating a new document always creates a new Browsershot instance, so mutable builder state is not shared between requests.

## Testing your Browsershot configuration

Use a custom Browsershot runner to inspect its exported `Command` and return a result without starting Chrome. For full output checks, run with Node, Puppeteer and a real Chrome executable. This package's engine suite checks the generated PDF with Poppler rather than only asserting that PDF bytes were returned.
