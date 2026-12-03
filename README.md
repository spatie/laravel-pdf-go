# Generate PDFs in Laravel Go applications

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-pdf-go?style=flat-square)](https://github.com/spatie/laravel-pdf-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-pdf-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-pdf-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-pdf-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-pdf-go)

Create PDFs from HTML and Laravel Go views. Choose Browsershot, Chrome, Gotenberg, Cloudflare, WeasyPrint or DOMPDF, then save the result, return it from a handler or attach it to mail.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-pdf-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-pdf-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-pdf-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-pdf-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ pdf.New() },
    }
}
```

The default Browsershot driver uses [browsershot-go](https://github.com/spatie/browsershot-go), Node.js, Puppeteer and Chrome. The separate Chrome driver needs only Chrome. See the [requirements](docs/requirements.md) for your driver. DOMPDF still needs PHP and Composer's `dompdf/dompdf`.

## Usage

```go
func DownloadInvoice(r *web.Request) *web.Response {
    return pdf.From(r).
        View("pdf.invoice", map[string]any{"Number": 42}).
        Format(pdf.A4).
        Download("invoice.pdf").
        Response(r)
}
```

Import `go.laravel.com/web` for the handler. From a job or listener, pass its `context.Context` instead of `r`. For HTML, use `pdf.From(ctx).HTML("<h1>Invoice</h1>").Save(ctx, "invoice.pdf")`.

Drivers, defaults, cache, encrypter and the queued job type are replaceable through `pdf.New(func(cfg *pdf.Config) { ... })`. Callbacks run after environment defaults. Builders are mutable and belong to one document. Factories belong to one application.

See the [documentation](https://spatie.be/docs/laravel-pdf-go/v1/introduction) or browse it [in this repository](docs/introduction.md). PHP-specific APIs use ordinary Go functions, typed queue jobs and explicit storage configuration. The [queued generation](docs/basic-usage/queued-pdf-generation.md) and [Lambda](docs/drivers/generating-pdfs-on-aws-lambda.md) pages explain those differences.

## Testing

```sh
go test -race ./...
```

Tests use an application-scoped `FakeDriver`, real Laravel host routes, storage and serialized queue jobs. Set `PDF_TEST_CHROME`, `PDF_TEST_WEASYPRINT` or `PDF_TEST_DOMPDF_AUTOLOAD` to run the external engine tests. Set `PDF_TEST_NODE_MODULES` to the absolute `node_modules` directory containing Puppeteer to also test Browsershot. Browser tests require Poppler's `pdfinfo` and `pdftotext`. CI runs the real engines on Linux as well as the unit suite on Linux, macOS and Windows.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-pdf-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
