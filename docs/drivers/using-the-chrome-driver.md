---
title: Using the Chrome driver
weight: 5
---

The Chrome driver uses [chromedp](https://github.com/chromedp/chromedp) to generate PDFs directly from Go. It is a good fit when you want a Chromium-based driver without Node.js or Puppeteer.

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

The driver requires a local Chrome or Chromium executable. It does not download a browser for you. If you need remote browsers or deeper Puppeteer customization, use Browsershot instead. Only disable the browser sandbox inside a separately secured environment.
