# Generate PDFs in Laravel Go applications

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-pdf-go?style=flat-square)](https://github.com/spatie/laravel-pdf-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-pdf-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-pdf-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-pdf-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-pdf-go)

This package provides a simple way to create PDFs in Laravel Go apps. It uses a driver-based architecture, so you can choose between Browsershot, Chrome, Gotenberg, Cloudflare, WeasyPrint and DOMPDF.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-pdf-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-pdf-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.2.0` or newer.

```sh
go get github.com/spatie/laravel-pdf-go@v0.1.2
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

See the [documentation](https://spatie.be/docs/laravel-pdf-go/v1/introduction) or browse it [in this repository](docs/introduction.md).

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
