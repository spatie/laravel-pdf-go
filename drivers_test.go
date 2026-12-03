package pdf_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	browsershot "github.com/spatie/browsershot-go"
	pdf "github.com/spatie/laravel-pdf-go"
)

func TestBrowsershotCustomizationAndOptions(t *testing.T) {
	var commands []browsershot.Command
	f, err := pdf.NewFactory(pdf.Config{Browsershot: pdf.BrowsershotDriver{
		ConfigurationKey: "runner-v1", ChromePath: "/custom/chrome", NoSandbox: true,
		Customize: func(b *browsershot.Browsershot) {
			b.WithRunner(func(_ context.Context, command browsershot.Command) (browsershot.Result, error) {
				commands = append(commands, command)
				encoded, _ := json.Marshal(base64.StdEncoding.EncodeToString(pdf.BlankPDF()))
				return browsershot.Result{Value: encoded}, nil
			})
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	b := f.HTML("<p>Invoice</p>").Format(pdf.A4).PaperSize(144, 216, pdf.Point).
		Margins(1, 2, 3, 4, pdf.Inch).Landscape().Scale(0.75).PageRanges("2-3").Tagged().DocumentOutline().
		FooterHTML("footer").WaitUntilReady("window.ready", 2*time.Second).
		WithBrowsershot(func(b *browsershot.Browsershot) { b.Scale(0.9) })
	data, err := b.Bytes(t.Context())
	if err != nil || !bytes.Equal(data, pdf.BlankPDF()) {
		t.Fatalf("Browsershot: %v", err)
	}
	options := commands[0].Options
	for key, want := range map[string]any{
		"width": "2in", "height": "3in", "landscape": true, "scale": 0.9, "pageRanges": "2-3", "tagged": true,
		"outline": true, "displayHeaderFooter": true, "headerTemplate": "<p></p>", "footerTemplate": "footer",
		"printBackground": true, "function": "window.ready", "functionTimeout": int64(2000), "executablePath": "/custom/chrome",
	} {
		if options[key] != want {
			t.Errorf("%s = %#v, want %#v", key, options[key], want)
		}
	}
	if _, exists := options["format"]; exists || options["margin"].(map[string]string)["left"] != "4in" {
		t.Fatalf("paper or margin options: %+v", options)
	}
	if _, err := b.Job(t.Context(), "invoice.pdf"); !errors.Is(err, pdf.ErrInvalid) {
		t.Fatalf("queued callback: %v", err)
	}
	if _, err := b.Cache(time.Hour).Bytes(t.Context()); !errors.Is(err, pdf.ErrInvalid) {
		t.Fatalf("cached callback without key: %v", err)
	}
	if _, err := f.HTML("<p>Fresh</p>").Bytes(t.Context()); err != nil {
		t.Fatal(err)
	}
	if commands[1].Options["scale"] != nil || commands[1].Options["footerTemplate"] != nil {
		t.Fatal("Browsershot state leaked between documents")
	}
	for _, key := range []string{"", "stable-v1"} {
		factory, err := pdf.NewFactory(pdf.Config{Browsershot: pdf.BrowsershotDriver{ConfigurationKey: key, Customize: func(*browsershot.Browsershot) {}}})
		if err != nil {
			t.Fatal(err)
		}
		_, err = factory.HTML("x").Job(t.Context(), "invoice.pdf")
		if key == "" && !errors.Is(err, pdf.ErrInvalid) || key != "" && err != nil {
			t.Fatalf("configuration key %q: %v", key, err)
		}
	}
}

func TestHTTPDriverRequestsAndFailures(t *testing.T) {
	r := pdf.Request{HTML: "<html><head></head><body>Invoice 42</body></html>", FooterHTML: "footer", Options: pdf.Options{PaperSize: &pdf.PaperSize{Width: 57, Height: 180, Unit: pdf.Millimeter}, Margins: &pdf.Margins{Top: 1, Right: 2, Bottom: 3, Left: 4, Unit: pdf.Centimeter}, Orientation: pdf.Landscape, Scale: 0.75, PageRanges: "2-3", Tagged: true, DocumentOutline: true}}
	cloudflare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != "POST" || request.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("incorrect Cloudflare auth")
		}
		var body struct {
			HTML    string         `json:"html"`
			Options map[string]any `json:"pdfOptions"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if !strings.Contains(body.HTML, "57mm 180mm") || body.Options["preferCSSPageSize"] != true || body.Options["scale"] != 0.75 || body.Options["pageRanges"] != "2-3" || body.Options["footerTemplate"] != "footer" || body.Options["headerTemplate"] != "<span></span>" || body.Options["outline"] != true || body.Options["margin"].(map[string]any)["left"] != "4cm" {
			t.Errorf("Cloudflare payload: %+v", body)
		}
		w.Write(pdf.BlankPDF())
	}))
	defer cloudflare.Close()
	d := pdf.CloudflareDriver{Token: "test-token", AccountID: "test-account", Endpoint: cloudflare.URL}
	data, err := d.Generate(t.Context(), r)
	if err != nil || !bytes.Equal(data, pdf.BlankPDF()) {
		t.Fatalf("Cloudflare: %v", err)
	}
	r.Options.WaitForReady = "window.pdfReady === true"
	gotenberg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		username, password, ok := request.BasicAuth()
		if !ok || username != "test-user" || password != "test-password" || request.URL.Path != "/forms/chromium/convert/html" {
			t.Error("incorrect Gotenberg URL/auth")
		}
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		defer request.MultipartForm.RemoveAll()
		for k, v := range map[string]string{"marginTop": "1cm", "marginLeft": "4cm", "landscape": "true", "scale": "0.75", "nativePageRanges": "2-3", "generateTaggedPdf": "true", "generateDocumentOutline": "true", "waitForExpression": r.Options.WaitForReady} {
			if request.FormValue(k) != v {
				t.Errorf("%s = %q, want %q", k, request.FormValue(k), v)
			}
		}
		files := request.MultipartForm.File["files"]
		if len(files) != 2 {
			t.Errorf("files = %d", len(files))
			return
		}
		for _, file := range files {
			reader, err := file.Open()
			if err != nil {
				t.Error(err)
				return
			}
			contents, _ := io.ReadAll(reader)
			reader.Close()
			if file.Filename == "index.html" && string(contents) != r.HTML || file.Filename == "footer.html" && string(contents) != "footer" {
				t.Error("incorrect uploaded HTML")
			}
		}
		w.Write(pdf.BlankPDF())
	}))
	defer gotenberg.Close()
	_, err = (pdf.GotenbergDriver{URL: gotenberg.URL, Username: "test-user", Password: "test-password"}).Generate(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{401, 429, 500} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			io.WriteString(w, "sensitive upstream HTML")
		}))
		_, err := (pdf.GotenbergDriver{URL: server.URL}).Generate(t.Context(), pdf.Request{HTML: "x"})
		server.Close()
		var httpError *pdf.HTTPError
		if !errors.As(err, &httpError) || httpError.StatusCode != status || strings.Contains(err.Error(), "sensitive") {
			t.Fatalf("HTTP failure: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := d.Generate(ctx, pdf.Request{HTML: "x"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestRealChromeReadinessPaginationMetadataAndEncryption(t *testing.T) {
	binary := os.Getenv("PDF_TEST_CHROME")
	if binary == "" {
		t.Skip("set PDF_TEST_CHROME for real Chrome integration")
	}
	for _, driver := range []string{"chrome", "browsershot"} {
		t.Run(driver, func(t *testing.T) { testRealBrowser(t, binary, driver) })
	}
}

func testRealBrowser(t *testing.T, binary, driver string) {
	if driver == "browsershot" && os.Getenv("PDF_TEST_NODE_MODULES") == "" {
		t.Skip("set PDF_TEST_NODE_MODULES for Browsershot integration")
	}
	f, err := pdf.NewFactory(pdf.Config{Driver: driver,
		Chrome:      pdf.ChromeDriver{Binary: binary, NoSandbox: true, Timeout: time.Minute},
		Browsershot: pdf.BrowsershotDriver{ChromePath: binary, NoSandbox: true, WriteOptionsToFile: true, Timeout: time.Minute, NodeModulesPath: os.Getenv("PDF_TEST_NODE_MODULES")},
	})
	if err != nil {
		t.Fatal(err)
	}
	html := `<!doctype html><html><body><h1>Invoice 42</h1><p id="total">Loading</p><div style="page-break-after:always"></div><h1>Second page</h1><script>setTimeout(() => { document.querySelector('#total').textContent = 'Total EUR 123.45'; window.pdfReady = true }, 180)</script></body></html>`
	b := f.HTML(html).PaperSize(160, 220, pdf.Millimeter).Margins(18, 12, 19, 14, pdf.Millimeter).HeaderHTML(`<div style="font-size:10px">Spatie invoice</div>`).FooterHTML(`<div style="font-size:10px">Page <span class="pageNumber"></span> of <span class="totalPages"></span></div>`).WaitUntilReady("", 3*time.Second).Tagged().DocumentOutline().Meta(pdf.Metadata{Title: "Invoice 42", Author: "Spatie"})
	dir := t.TempDir()
	if path := os.Getenv("PDF_TEST_ARTIFACTS"); path != "" {
		dir = path
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, driver+"-invoice.pdf")
	if err := b.Save(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	text := commandOutput(t, "pdftotext", path, "-")
	for _, want := range []string{"Total EUR 123.45", "Second page", "Spatie invoice", "Page 1 of 2", "Page 2 of 2"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
	info := commandOutput(t, "pdfinfo", path)
	// Chrome rounds paper dimensions to device pixels before converting to points.
	var width, height float64
	for _, line := range strings.Split(info, "\n") {
		if strings.HasPrefix(line, "Page size:") {
			fmt.Sscanf(line, "Page size: %f x %f pts", &width, &height)
		}
	}
	if math.Abs(width-160/25.4*72) > 1 || math.Abs(height-220/25.4*72) > 1 || !strings.Contains(info, "Invoice 42") {
		t.Fatalf("unexpected PDF dimensions/metadata: %s", info)
	}
	encrypted := filepath.Join(dir, driver+"-encrypted.pdf")
	if err := b.Encrypt(pdf.Encryption{UserPassword: "test-user", OwnerPassword: "test-owner", Permissions: []pdf.Permission{pdf.Print}}).Save(t.Context(), encrypted); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(commandOutput(t, "pdftotext", "-opw", "test-owner", encrypted, "-"), "Total EUR 123.45") {
		t.Fatal("encrypted PDF lost content")
	}
	if err := exec.Command("pdfinfo", encrypted).Run(); err == nil {
		t.Fatal("PDF opened without password")
	}
	if _, err := f.HTML("<p>Never ready</p>").WaitUntilReady("false", 30*time.Millisecond).Bytes(t.Context()); err == nil {
		t.Fatal("readiness timeout silently succeeded")
	}
}

func TestRealProcessDrivers(t *testing.T) {
	var drivers []struct {
		name   string
		driver pdf.Driver
	}
	if binary := os.Getenv("PDF_TEST_WEASYPRINT"); binary != "" {
		drivers = append(drivers, struct {
			name   string
			driver pdf.Driver
		}{"weasyprint", pdf.WeasyPrintDriver{Binary: binary}})
	}
	if autoload := os.Getenv("PDF_TEST_DOMPDF_AUTOLOAD"); autoload != "" {
		drivers = append(drivers, struct {
			name   string
			driver pdf.Driver
		}{"dompdf", pdf.DOMPDFDriver{Autoload: autoload}})
	}
	if len(drivers) == 0 {
		t.Skip("set PDF_TEST_WEASYPRINT or PDF_TEST_DOMPDF_AUTOLOAD for external engine integration")
	}
	for _, test := range drivers {
		t.Run(test.name, func(t *testing.T) {
			f, err := pdf.NewFactory(pdf.Config{Driver: test.name, Drivers: map[string]pdf.Driver{test.name: test.driver}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "invoice.pdf")
			if err := f.HTML("<html><body><h1>Process invoice 42</h1></body></html>").PaperSize(150, 210, pdf.Millimeter).Margins(10, 12, 14, 16, pdf.Millimeter).HeaderHTML("Acme header").FooterHTML("Invoice footer").Save(t.Context(), path); err != nil {
				t.Fatal(err)
			}
			text := commandOutput(t, "pdftotext", path, "-")
			if !strings.Contains(text, "Process invoice 42") || !strings.Contains(text, "Acme header") || !strings.Contains(text, "Invoice footer") {
				t.Fatalf("process output: %q", text)
			}
		})
	}
}

func commandOutput(t *testing.T, binary string, args ...string) string {
	t.Helper()
	data, err := exec.Command(binary, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v: %s", binary, err, data)
	}
	return string(data)
}
