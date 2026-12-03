---
title: Using the Chrome driver
weight: 5
---

The Chrome driver talks directly to Chrome or Chromium with chromedp. It needs no PHP or Node.js runtime.

## Getting started

Install Chrome and set `LARAVEL_PDF_DRIVER=chrome`. Use `LARAVEL_PDF_CHROME_BINARY` when the executable is not discoverable on PATH.

## Supported options

Format, custom size, margins, orientation, scale, ranges, tagged PDFs, outline, JavaScript readiness and header/footer templates are supported. Backgrounds print by default. Metadata and encryption run after Chrome returns its PDF.

## Configuration

```go
pdf.New(func(c *pdf.Config) {
    c.Chrome.Binary = "/usr/bin/chromium"
    c.Chrome.Timeout = time.Minute
    c.Chrome.Flags = map[string]any{"disable-dev-shm-usage": true}
})
```

`UserDataDir` selects a persistent browser profile. `Environment` supplies `NAME=value` entries. Do not share one persistent profile between concurrent browser processes. Unlike PHP's separate startup and operation deadlines, Go applies one context-aware overall `Timeout`, with a separate per-document readiness timeout.

## Using Chrome for specific PDFs only

Call `Driver("chrome")` on the builder. Use Browsershot when you need its remote-browser and custom-runner APIs.

## Limitations

Browser headers and footers need their own inline styles and page margins. Use absolute asset URLs or data URIs. Chrome rounds dimensions to device pixels, so point dimensions may differ slightly from a requested metric size. For untrusted content, isolate the browser and restrict its network and filesystem access. `NoSandbox` is only appropriate inside a separately secured environment.
