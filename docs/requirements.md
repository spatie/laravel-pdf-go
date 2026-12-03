---
title: Requirements
weight: 3
---

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`. Each driver has its own runtime requirements. Metadata and AES-256 encryption run in Go and do not need qpdf.

## DOMPDF driver

Install PHP with the extensions required by `dompdf/dompdf`, then run `composer require dompdf/dompdf` in your application. Set `LARAVEL_PDF_DOMPDF_AUTOLOAD` to its absolute `vendor/autoload.php` path. No Go-native DOMPDF engine is implied.

## Browsershot driver (default)

Install Node 22.12 or newer, Puppeteer 23 or newer and Chrome or Chromium. Run `npm install puppeteer` in your application. Browsershot Go embeds its Node runner, so no PHP runtime is needed. Remote Chrome and custom runners can replace local browser execution. The separate Chrome driver does not need Node or Puppeteer.

## Gotenberg driver

A running Gotenberg 8 instance is required. Go sends HTML and options to its Chromium conversion endpoint. No browser needs to be installed on the application server.

## WeasyPrint driver

Install the WeasyPrint binary and its platform dependencies. There is no PHP wrapper dependency in Go. Tagged PDF support needs a WeasyPrint version with `--pdf-tags`.

## Cloudflare driver

You need a Cloudflare account with Browser Run enabled and an API token with the corresponding permission. Set `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_API_TOKEN`.

## Chrome driver

Install a Chrome or Chromium executable. This driver does not need PHP or Node.js. `LARAVEL_PDF_CHROME_BINARY` selects a nonstandard executable.

Only render trusted HTML and trusted resource URLs. Browser and process drivers can execute JavaScript or fetch resources with the server's network access. Use process isolation and network restrictions for untrusted documents. Queues and caches may contain PDF content and passwords, so protect their storage and access.
