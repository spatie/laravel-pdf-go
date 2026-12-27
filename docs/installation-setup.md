---
title: Installation & setup
weight: 4
---

## Upgrading to v0.1.5

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Install the package with Go:

```sh
go get github.com/spatie/laravel-pdf-go@v0.1.5
```

Add it to your application's `bootstrap/app.go` options:

```go
import (
    pdf "github.com/spatie/laravel-pdf-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{pdf.New()},
    }
}
```

Installing the module does not activate it. Keep the rest of your application's options when adding the package. `pdf.From(ctx)` resolves the factory in that application. Handlers can pass their `*web.Request` as the context.

## Choosing a driver

Set `LARAVEL_PDF_DRIVER` to `browsershot`, `cloudflare`, `gotenberg`, `weasyprint`, `dompdf` or `chrome`. Follow the [requirements](requirements.md) for that driver.

### Browsershot driver (default)

Install Node 22.12+, Puppeteer 23+ and Chrome. Go uses the released Browsershot Go module with its embedded Node runner rather than the PHP package. See [customizing Browsershot](drivers/customizing-browsershot.md).

### Cloudflare driver

```dotenv
LARAVEL_PDF_DRIVER=cloudflare
CLOUDFLARE_ACCOUNT_ID=your-account-id
CLOUDFLARE_API_TOKEN=your-api-token
```

### Gotenberg driver

```dotenv
LARAVEL_PDF_DRIVER=gotenberg
GOTENBERG_URL=http://gotenberg:3000
```

Optional `GOTENBERG_USERNAME` and `GOTENBERG_PASSWORD` enable HTTP Basic authentication.

### WeasyPrint driver

Set `LARAVEL_PDF_DRIVER=weasyprint`. `LARAVEL_PDF_WEASYPRINT_BINARY` defaults to `weasyprint` on PATH. Other options belong in `Config.WeasyPrint`.

### DOMPDF driver

Set `LARAVEL_PDF_DRIVER=dompdf` and `LARAVEL_PDF_DOMPDF_AUTOLOAD=/absolute/path/vendor/autoload.php`. This is the only bundled driver requiring a PHP runtime.

### Chrome driver

Set `LARAVEL_PDF_DRIVER=chrome`. Use `LARAVEL_PDF_CHROME_BINARY` for a specific browser path. Only disable the browser sandbox in an appropriately isolated environment.

## Package skills

This repository includes package-development and version-matched Laravel Go skills in `.agents/skills`. Laravel Boost's PHP package installer is not used by this Go module.

## Configuration

There is no config-publishing command in Go. Pass callbacks after environment defaults:

```go
pdf.New(func(c *pdf.Config) {
    c.Driver = "chrome"
    c.Defaults = func(b *pdf.Builder) {
        b.Format(pdf.A4).Margins(15, 15, 15, 15, pdf.Millimeter)
    }
})
```

See [driver configuration](drivers/configuration.md) for all environment settings and replacement contracts. Outside Laravel, `pdf.NewFactory(pdf.Config{...})` can generate HTML and save local files. Framework views, disks, queues and the default cache require an application context.
