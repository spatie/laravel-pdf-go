---
title: Caching PDFs
weight: 6
---

Rendering a PDF with a Chromium-based driver is relatively expensive. When the same document is generated repeatedly, you can cache the rendered result instead of generating it again.

## Caching a render

```go
err := pdf.From(ctx).View("pdf/invoice", invoice).
    Cache(time.Hour).Save(ctx, "invoice.pdf")
```

Caching applies to synchronous output, including `Save`, `Bytes`, `Base64`, `Response` and `Attachment`. It stores the final result after metadata, custom processing and encryption.

## Setting a lifetime

Go accepts `time.Duration`, such as `time.Hour` or `24*time.Hour`. To expire at a specific moment, calculate a duration using your application's clock. Registration defaults to one day. `Cache(0)` uses Laravel Go's zero-lifetime behavior, which does not retain the generated result. Negative lifetimes return `ErrInvalid`.

Unlike PHP's nullable TTL, Laravel Go v0.1.0 has no forever-cache helper. Supply a custom `Cache` implementation if you need non-expiring entries.

## Caching every PDF by default

Set `LARAVEL_PDF_CACHE_AUTOMATIC=true` or configure `AutomaticCache`. `DontCache()` bypasses it for one document. `LARAVEL_PDF_CACHE_TTL` is the default lifetime in seconds.

## How the cache key is determined

The key hashes rendered HTML, header, footer, options, metadata, encryption settings and the identities of the driver, encrypter and post-processors. Input changes get different entries. Passwords are part of the hash input, not plaintext cache keys.

Pass an additional key with `Cache(time.Hour, "invoice-42")`. In Go this is an extra namespace component, not a replacement for the input fingerprint. It cannot accidentally make different rendered input share one entry.

## Configuring the cache

```go
pdf.New(func(c *pdf.Config) {
    c.AutomaticCache = true
    c.CacheTTL = 24 * time.Hour
    c.CacheStore = "redis"
    c.CachePrefix = "invoice-pdfs"
})
```

An empty store name uses the application's default cache. Expiry uses Laravel's application clock, so time travel works in tests. Outside Laravel, configure a custom cache before enabling caching.

## Customizing the caching behaviour

Set `Config.Cache` to an implementation of:

```go
type Cache interface {
    Remember(context.Context, string, time.Duration,
        func(context.Context) ([]byte, error)) ([]byte, error)
}
```

The string is the complete hashed key. Call the function on a miss and return its error without storing a failed generation. Custom adapters must be safe for the concurrency your application uses.

## Caching and Browsershot callbacks

Per-document Browsershot customization cannot be fingerprinted. Caching such a document requires an explicit key. Make that key change whenever the callback's behavior changes. Named drivers must include all output-affecting settings in their identity.

## Caching and queued generation

Like PHP, queued PDF generation bypasses caching. Its job contains a snapshot of rendered input and uses the worker's configured named driver and encrypter.
