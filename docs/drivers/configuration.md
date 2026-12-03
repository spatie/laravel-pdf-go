---
title: Configuration
weight: 1
---

Laravel PDF supports configuration-based customization, allowing you to set default options that apply to all PDF generation in your application.

## Configuration callbacks

Go does not publish a PHP configuration file. Pass callbacks to `pdf.New`. Environment defaults are read first, and callbacks run afterward in the order supplied:

```go
pdf.New(func(c *pdf.Config) {
    c.Driver = "chrome"
    c.Chrome.Timeout = time.Minute
})
```

## Selecting a driver

Set `Config.Driver` to choose the PDF generation backend. Supported values are `browsershot`, `chrome`, `cloudflare`, `dompdf`, `gotenberg` and `weasyprint`. The default is `browsershot`.

## Browsershot configuration

Configure paths to Node.js, npm, Chrome and the other binaries through `Config.Browsershot`. See [customizing Browsershot](customizing-browsershot.md) for an example.

## Cloudflare configuration

Set `Config.Cloudflare.Token` and `Config.Cloudflare.AccountID` to your Cloudflare Browser Run API credentials.

## Chrome configuration

Use `Config.Chrome` to set a browser path, timeout, user data directory, flags or environment variables. Unlike PHP's separate startup and operation timeouts, Go uses one overall `Timeout`, which defaults to 30 seconds.

## Gotenberg configuration

Set `Config.Gotenberg.URL` to your Gotenberg instance. It defaults to `http://localhost:3000`. Set `Username` and `Password` if your instance requires Basic authentication.

## WeasyPrint configuration

Set `Config.WeasyPrint.Binary` to the WeasyPrint executable. It defaults to `weasyprint` on PATH. `Timeout` defaults to 10 seconds when the package is registered with Laravel.

## DOMPDF configuration

Set `Config.DOMPDF.Autoload` to your Composer autoloader's absolute path. `RemoteEnabled` allows external images and CSS, and is off by default. Use `Chroot` to restrict local file access. `FontDir` and `FontCache` select writable directories for fonts and font metrics.

## Environment variables

| Variable | Default |
| --- | --- |
| `LARAVEL_PDF_DRIVER` | `browsershot` |
| `LARAVEL_PDF_CACHE_AUTOMATIC` | `false` |
| `LARAVEL_PDF_CACHE_TTL` | `86400` seconds |
| `LARAVEL_PDF_CACHE_STORE` | Application default |
| `LARAVEL_PDF_NODE_BINARY` | Node on PATH |
| `LARAVEL_PDF_NPM_BINARY` | npm on PATH |
| `LARAVEL_PDF_CHROME_PATH` | Puppeteer browser discovery |
| `LARAVEL_PDF_NODE_MODULES_PATH` | Node module resolution |
| `LARAVEL_PDF_INCLUDE_PATH` | Inherited PATH |
| `LARAVEL_PDF_BIN_PATH` | Embedded Browsershot runner |
| `LARAVEL_PDF_TEMP_PATH` | OS temporary directory |
| `LARAVEL_PDF_WRITE_OPTIONS_TO_FILE` | `true` |
| `LARAVEL_PDF_NO_SANDBOX` | `false` |
| `LARAVEL_PDF_CHROME_BINARY` | Browser discovery |
| `LARAVEL_PDF_CHROME_NO_SANDBOX` | `false` |
| `LARAVEL_PDF_CHROME_TIMEOUT` | `30000` milliseconds |
| `LARAVEL_PDF_CHROME_USER_DATA_DIR` | Temporary profile |
| `CLOUDFLARE_API_TOKEN` | None |
| `CLOUDFLARE_ACCOUNT_ID` | None |
| `GOTENBERG_URL` | `http://localhost:3000` |
| `GOTENBERG_USERNAME` | None |
| `GOTENBERG_PASSWORD` | None |
| `LARAVEL_PDF_WEASYPRINT_BINARY` | `weasyprint` |
| `LARAVEL_PDF_PHP_BINARY` | `php` |
| `LARAVEL_PDF_DOMPDF_AUTOLOAD` | None |
| `LARAVEL_PDF_DOMPDF_REMOTE_ENABLED` | `false` |
| `LARAVEL_PDF_DOMPDF_CHROOT` | DOMPDF default |
| `LARAVEL_PDF_DOMPDF_FONT_DIR` | DOMPDF default |
| `LARAVEL_PDF_DOMPDF_FONT_CACHE` | Font directory |

## Runtime driver switching

```go
func saveInvoice(ctx context.Context) error {
    return pdf.From(ctx).HTML("<h1>Invoice</h1>").
        Driver("gotenberg").Save(ctx, "invoice.pdf")
}
```

`SetDriver(instance)` supplies a driver for one document. Register a named driver in configuration when it must also work in queued jobs.

## Overriding Browsershot configuration

Use `WithBrowsershot` to override defaults for an individual PDF. The callback runs after the configuration defaults are applied. See [customizing Browsershot](customizing-browsershot.md).
