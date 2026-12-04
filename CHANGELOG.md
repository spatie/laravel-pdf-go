# Changelog

All notable changes will be documented here.

## v0.1.2

- Require Laravel Go v0.2.0 and use its lazy named-cache selector.

## v0.1.1

- Return independent paper size and margin options from `RenderRequest` so callers cannot mutate the builder or later queued jobs.
- Correct nested view names throughout the examples to use Laravel Go's dotted notation.

## v0.1.0

Initial Go port of Spatie's laravel-pdf.

- HTML and Laravel Go views, formatting, headers and footers, page breaks and readiness.
- Browsershot, Chrome, Cloudflare, Gotenberg, WeasyPrint and DOMPDF drivers.
- Local and named-disk saves, HTTP responses, mail attachments and base64 output.
- Replaceable drivers, cache, encrypter, defaults, post-processors and queued job construction.
- Serializable Laravel jobs with worker configuration checks.
- Render caching, Unicode metadata and Go-native AES-256 encryption and decryption.
- Documentation following the PHP package's page hierarchy.

Go-specific differences are documented where they apply. Builders are mutable per-document values. Typed jobs replace serialized callbacks. Disk adapters own visibility. DOMPDF still needs PHP. Lambda deployment is application-owned rather than a PHP Sidecar integration.
