---
title: Testing PDFs
weight: 7
---

You can test document input without starting a browser. Install one `FakeDriver` in your isolated Laravel test application:

```go
fake := &pdf.FakeDriver{}
client := laraveltest.New(t, laravel.Options{
    Packages: []laravel.Package{pdf.New(func(c *pdf.Config) {
        c.Driver = "fake"
        c.Drivers = map[string]pdf.Driver{"fake": fake}
    })},
})
```

## Faked PDF contents

While faking, no Chrome is started and no request is made to a remote PDF service. The fake returns a tiny valid PDF with a single blank page. This lets code that writes PDF bytes, encodes them or attaches them to mail keep working in your tests.

Metadata and encryption still run, so you can test those features without Chrome. `pdf.BlankPDF()` is available for your own fake drivers.

## Saved and response assertions

Use Laravel's HTTP assertions for the response and `laraveltest.FakeDisk` for saved files. Read disk bytes with `storage.Use(name).Get`. Assert `Content-Type: application/pdf` and the expected `Content-Disposition` through a real application route.

## Input assertions

```go
requests := fake.Requests()
if len(requests) != 1 || !strings.Contains(requests[0].HTML, "Invoice 42") {
    t.Fatal("invoice was not rendered")
}
```

Requests include rendered body, header, footer and all formatting options. To inspect one builder before rendering, use `RenderRequest(ctx)`. `Contains(ctx, texts...)` reports whether any supplied text occurs in its rendered HTML, not in the PDF's encoded byte streams.

## Queued PDF assertions

Use Laravel's queue fake, then inspect `Pushed[pdf.GenerateJob]()` or the configured replacement type. Run the recorded job with `client.Attempt` to exercise serialization and execution. Do not test only that a job was pushed when the important behavior is the generated document.

## Real engine tests

Run `go test -race ./...` for the unit and application suite. Set `PDF_TEST_CHROME` to a browser executable, `PDF_TEST_WEASYPRINT` to WeasyPrint and `PDF_TEST_DOMPDF_AUTOLOAD` to a Composer autoloader to enable the integration tests. They use Poppler's `pdfinfo` and `pdftotext` to check real output. Without those variables, external engines are skipped, not simulated.
