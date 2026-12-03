---
title: Configuration
weight: 1
---

## Configuration callbacks

Go does not publish a PHP configuration file. Pass callbacks to `pdf.New`. Environment defaults are read first, and callbacks run afterward in the order supplied:

```go
pdf.New(func(c *pdf.Config) {
    c.Driver = "chrome"
    c.Chrome.Timeout = time.Minute
})
```

## Selecting a driver

The default is `browsershot`. Available names are `browsershot`, `chrome`, `cloudflare`, `gotenberg`, `weasyprint` and `dompdf`. Unknown default names stop registration with an error. Register your own name with `Config.Drivers`.

## Browsershot configuration

See [customizing Browsershot](customizing-browsershot.md). Browsershot Go retains a Node/Puppeteer runner. Its binary, module, include-path, temporary-directory and runner settings remain configurable. The separate Chrome driver is Go-native.

## Cloudflare configuration

`Config.Cloudflare` accepts `Token`, `AccountID`, optional `Endpoint` and an injectable `*http.Client`. The endpoint override supports proxies and local integration tests. Account and token are required at render time.

## Chrome configuration

`Config.Chrome` accepts `Binary`, `NoSandbox`, `Timeout`, `UserDataDir`, `Flags map[string]any` and `Environment []string`. The overall timeout defaults to 30 seconds. Environment entries use `NAME=value` strings. Flags follow chromedp's accepted types. Do not disable the sandbox for untrusted documents.

## Gotenberg configuration

`Config.Gotenberg` accepts `URL`, `Username`, `Password` and an injectable HTTP client. The URL defaults to `http://localhost:3000`. The client defaults to a 60-second timeout. Non-2xx responses return `*pdf.HTTPError`, with the status but without provider bodies that might contain sensitive HTML.

## WeasyPrint configuration

`Config.WeasyPrint` accepts `Binary`, `Timeout` and `Arguments []string`. Registration defaults to a 10-second timeout. Standalone zero-value drivers use 30 seconds. Arguments are passed directly to the executable, never through a shell. Only accept arguments from trusted application configuration.

## DOMPDF configuration

`Config.DOMPDF` accepts `PHP`, `Autoload`, `RemoteEnabled`, `Chroot`, `FontDir`, `FontCache` and `Timeout`. The executable defaults to `php`. An absolute Composer autoloader path is required. Remote resources are disabled by default. The font cache defaults to the configured font directory.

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
err := pdf.From(ctx).HTML("<h1>Invoice</h1>").
    Driver("gotenberg").Save(ctx, "invoice.pdf")
```

`SetDriver(instance)` supplies a driver for one document. Register a named driver in configuration when it must also work in queued jobs. Use `Config.Defaults` for formatting, `Config.Cache` for cache replacement, `Config.Encrypter` for encryption replacement and `Config.JobFactory` for a custom queued job type. Do not register a second factory service to override the package in Laravel Go v0.1.0.
