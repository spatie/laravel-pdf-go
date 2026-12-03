package pdf_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	pdf "github.com/spatie/laravel-pdf-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func app(t testing.TB, fake *pdf.FakeDriver, changes ...func(*pdf.Config)) *laraveltest.Client {
	t.Helper()
	changes = append([]func(*pdf.Config){func(c *pdf.Config) {
		c.Driver = "fake"
		c.Drivers = map[string]pdf.Driver{"fake": fake}
		c.CacheTTL = time.Hour
	}}, changes...)
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pdf.New(changes...)},
		Register: func(r *laravel.Registrar) error {
			r.Views("invoices", fstest.MapFS{"pdf/body.html": {Data: []byte(`<h1>Invoice {{.Number}}</h1>{{pageBreak}}<p>{{.Customer}}</p>`)}, "footer.html": {Data: []byte(`<footer>{{.}} {{pageNumber}} / {{totalPages}}</footer>`)}})
			return nil
		},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/invoice", func(r *web.Request) *web.Response {
				return pdf.From(r).View("invoices::pdf.body", map[string]any{"Number": 42, "Customer": "Alice & Bob"}).FooterView("invoices::footer", "Acme").Format(pdf.A5).Margins(11, 12, 13, 14, pdf.Millimeter).Landscape().Download("invoice-42").Headers(http.Header{"X-Invoice": {"42"}}).Response(r)
			})
		}},
	}, laraveltest.FakeDisk("public"))
}

func TestViewsResponseStorageAndMail(t *testing.T) {
	fake := &pdf.FakeDriver{}
	client := app(t, fake)
	client.Get("/invoice").AssertOK().AssertHeader("Content-Type", "application/pdf").AssertHeader("Content-Disposition", "attachment; filename=invoice-42.pdf").AssertHeader("X-Invoice", "42")
	requests := fake.Requests()
	if len(requests) != 1 {
		t.Fatalf("requests = %d", len(requests))
	}
	r := requests[0]
	if !strings.Contains(r.HTML, "Invoice 42") || !strings.Contains(r.HTML, "Alice &amp; Bob") || !strings.Contains(r.HTML, "page-break-after") || !strings.Contains(r.FooterHTML, `class="totalPages"`) || r.Options.Orientation != pdf.Landscape || r.Options.Margins.Left != 14 || r.Options.Format != pdf.A5 {
		t.Fatalf("wrong render: %+v", r)
	}
	b := pdf.From(client.Context()).HTML("<p>Mail invoice</p>").Name("invoice")
	if err := b.Disk("public").Save(client.Context(), "invoices/42.pdf"); err != nil {
		t.Fatal(err)
	}
	data, err := storage.Use("public").Get(client.Context(), "invoices/42.pdf")
	if err != nil || !bytes.Equal(data, pdf.BlankPDF()) {
		t.Fatalf("disk PDF: %v", err)
	}
	attachment, err := b.Attachment(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	email, err := mail.Render(client.Context(), mail.Message{Subject: "Invoice", Text: "Attached", Attachments: []mail.Attachment{attachment}})
	if err != nil {
		t.Fatal(err)
	}
	mime, err := email.MIME(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(mime, []byte("invoice.pdf")) || !bytes.Contains(mime, []byte("application/pdf")) {
		t.Fatal("missing PDF attachment")
	}
	encoded, err := b.Base64(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !bytes.Equal(decoded, data) {
		t.Fatal("incorrect base64 PDF")
	}
	if _, err := pdf.From(client.Context()).View("missing", nil).Bytes(client.Context()); err == nil {
		t.Fatal("missing view should fail")
	}
}

func TestRenderedRequestsOwnTheirOptions(t *testing.T) {
	fake := &pdf.FakeDriver{}
	client := app(t, fake)
	builder := pdf.From(client.Context()).HTML("invoice").
		PaperSize(123, 234, pdf.Millimeter).Margins(11, 12, 13, 14, pdf.Millimeter)
	request, err := builder.RenderRequest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	request.Options.PaperSize.Width = 999
	request.Options.Margins.Left = 888
	job, err := builder.Job(client.Context(), filepath.Join(t.TempDir(), "invoice.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(job).AssertSucceeded()
	got := fake.Requests()[0].Options
	if got.PaperSize.Width != 123 || got.Margins.Left != 14 {
		t.Fatalf("rendered request changed the builder's options: %+v %+v", got.PaperSize, got.Margins)
	}
}

func TestCacheUsesAppClockAndAllOutputInputs(t *testing.T) {
	fake := &pdf.FakeDriver{}
	client := app(t, fake, func(c *pdf.Config) { c.AutomaticCache = true; c.Defaults = func(b *pdf.Builder) { b.Format(pdf.A3) } })
	f := pdf.From(client.Context())
	render := func(b *pdf.Builder) {
		t.Helper()
		if _, err := b.Bytes(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	render(f.HTML("one"))
	render(f.HTML("one"))
	if len(fake.Requests()) != 1 {
		t.Fatal("identical requests did not hit cache")
	}
	render(f.HTML("two"))
	render(f.HTML("one").FooterHTML("footer"))
	render(f.HTML("one").Format(pdf.A4))
	render(f.HTML("one").Meta(pdf.Metadata{Title: "different"}))
	render(f.HTML("one").Encrypt(pdf.Encryption{UserPassword: "test-user"}))
	if len(fake.Requests()) != 6 {
		t.Fatal("changed inputs reused cached PDF")
	}
	client.Travel(2 * time.Hour)
	render(f.HTML("one"))
	render(f.HTML("one").DontCache())
	if len(fake.Requests()) != 8 {
		t.Fatal("expiry or DontCache did not render again")
	}
	if fake.Requests()[0].Options.Format != pdf.A3 {
		t.Fatal("defaults missing")
	}
	other := app(t, &pdf.FakeDriver{})
	if _, err := pdf.From(other.Context()).HTML("one").Bytes(other.Context()); err != nil {
		t.Fatal(err)
	}
}

type replacementJob struct {
	PDF    pdf.GenerateJob `json:"pdf"`
	Marker string          `json:"marker"`
}

func (j replacementJob) Handle(ctx context.Context) error {
	if j.Marker != "custom" {
		return errors.New("custom job data lost")
	}
	return j.PDF.Handle(ctx)
}
func (replacementJob) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Timeout: 2 * time.Minute}
}

func TestCustomJobSurvivesSerializationAndRunsWithConfiguredDriver(t *testing.T) {
	fake := &pdf.FakeDriver{}
	client := app(t, fake, func(c *pdf.Config) {
		c.JobFactory = func(j pdf.GenerateJob) any { return replacementJob{PDF: j, Marker: "custom"} }
	})
	queued := queuetest.New(client)
	_, err := pdf.From(client.Context()).HTML("queued invoice").FooterHTML("queued footer").Disk("public").WaitUntilReady("window.invoiceReady", 1250*time.Millisecond).Meta(pdf.Metadata{Title: "Queued 42"}).Encrypt(pdf.Encryption{UserPassword: "test-user", OwnerPassword: "test-owner"}).SaveQueued(client.Context(), "queued.pdf", queue.OnQueue("pdfs").Delay(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	jobs := queued.Pushed[replacementJob]()
	if len(jobs) != 1 {
		t.Fatalf("custom jobs = %d", len(jobs))
	}
	job := jobs[0]
	if job.Queue != "pdfs" || job.Delay != time.Minute || job.Job.PDF.Request.FooterHTML != "queued footer" || job.Job.Marker != "custom" || job.Job.PDF.Request.Options.ReadyTimeout != 1250*time.Millisecond {
		t.Fatalf("payload = %+v", job)
	}
	if job.Job.PDF.Encryption.Permissions != nil {
		t.Fatal("serialization changed unrestricted permissions to an empty restricted list")
	}
	client.Attempt(job.Job).AssertSucceeded()
	data, err := storage.Use("public").Get(client.Context(), "queued.pdf")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := pdf.From(client.Context()).Decrypt(client.Context(), data, "test-user")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := api.ReadAndValidate(client.Context(), bytes.NewReader(decoded), model.NewDefaultConfiguration())
	if err != nil {
		t.Fatal(err)
	}
	if doc.PageCount != 1 || doc.Title != "Queued 42" {
		t.Fatalf("queued PDF: pages = %d, title = %q", doc.PageCount, doc.Title)
	}
	bad := job.Job.PDF
	bad.DriverIdentity = "wrong"
	if err := bad.Handle(client.Context()); !errors.Is(err, pdf.ErrInvalid) {
		t.Fatalf("mismatched driver: %v", err)
	}
}

type fixedPasswordEncrypter struct{ pdf.DefaultEncrypter }

func (fixedPasswordEncrypter) Identity() string { return "fixed-password-v1" }
func (fixedPasswordEncrypter) Encrypt(ctx context.Context, data []byte, settings pdf.Encryption) ([]byte, error) {
	settings.UserPassword = "overridden"
	return (pdf.DefaultEncrypter{}).Encrypt(ctx, data, settings)
}

type seededCache struct{ data []byte }

func (c seededCache) Remember(context.Context, string, time.Duration, func(context.Context) ([]byte, error)) ([]byte, error) {
	return c.data, nil
}

func TestCustomCacheAndEncrypterAreUsedByOutputsAndWorkers(t *testing.T) {
	cached := append(pdf.BlankPDF(), []byte("\n% cached result\n")...)
	client := app(t, &pdf.FakeDriver{}, func(c *pdf.Config) {
		c.Cache = seededCache{cached}
		c.AutomaticCache = true
		c.Encrypter = fixedPasswordEncrypter{}
	})
	ctx := client.Context()
	f := pdf.From(ctx)
	data, err := f.HTML("cached").Bytes(ctx)
	if err != nil || !bytes.Equal(data, cached) {
		t.Fatalf("custom cache result: %v", err)
	}
	for _, queued := range []bool{false, true} {
		b := f.HTML("generated").Disk("public").DontCache().Encrypt(pdf.Encryption{UserPassword: "original"})
		if queued {
			job, err := b.Job(ctx, "custom.pdf")
			if err != nil {
				t.Fatal(err)
			}
			client.Attempt(job).AssertSucceeded()
		} else if err := b.Save(ctx, "custom.pdf"); err != nil {
			t.Fatal(err)
		}
		data, err := storage.Use("public").Get(ctx, "custom.pdf")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Decrypt(ctx, data, "overridden"); err != nil {
			t.Fatalf("custom encrypter was not used: %v", err)
		}
		if _, err := f.Decrypt(ctx, data, "original"); err == nil {
			t.Fatal("original password unexpectedly worked")
		}
	}
}

func TestRegistrationIsAppScopedAndCallbacksOverrideEnvironment(t *testing.T) {
	chrome := &pdf.FakeDriver{}
	cloudflare := &pdf.FakeDriver{}
	pkg := pdf.New(func(c *pdf.Config) {
		c.Drivers = map[string]pdf.Driver{"chrome": chrome, "cloudflare": cloudflare}
		if c.Driver == "cloudflare" {
			c.Defaults = func(b *pdf.Builder) { b.Format(pdf.A3) }
		}
	})
	first := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}}, laraveltest.Env(map[string]string{"LARAVEL_PDF_DRIVER": "chrome"}))
	second := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}}, laraveltest.Env(map[string]string{"LARAVEL_PDF_DRIVER": "cloudflare"}))
	for _, client := range []*laraveltest.Client{first, second, first} {
		if _, err := pdf.From(client.Context()).HTML("scoped").Bytes(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if len(chrome.Requests()) != 2 || len(cloudflare.Requests()) != 1 || chrome.Requests()[0].Options.Format != "" || cloudflare.Requests()[0].Options.Format != pdf.A3 {
		t.Fatal("environment or defaults leaked between applications")
	}
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pdf.New(func(c *pdf.Config) {
		c.Driver = "fake"
		c.Drivers = map[string]pdf.Driver{"fake": chrome}
	})}}, laraveltest.Env(map[string]string{"LARAVEL_PDF_DRIVER": "not-registered"}))
	if _, err := pdf.From(client.Context()).HTML("override").Bytes(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestEncryptionMetadataAndPermissions(t *testing.T) {
	f, err := pdf.NewFactory(pdf.Config{Driver: "fake", Drivers: map[string]pdf.Driver{"fake": &pdf.FakeDriver{}}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, permissions := range [][]pdf.Permission{nil, {}, {pdf.Print, pdf.Copy}} {
		t.Run(fmt.Sprint(permissions), func(t *testing.T) {
			data, err := f.HTML("test").Meta(pdf.Metadata{Title: "Factuur 日本語", Author: "Spatie", Keywords: "invoice,42", CreationDate: "D:20261202120000Z"}).Encrypt(pdf.Encryption{UserPassword: "test-user", OwnerPassword: "test-owner", Permissions: permissions}).Bytes(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Decrypt(ctx, data, "incorrect"); err == nil {
				t.Fatal("wrong password accepted")
			}
			cfg := model.NewDefaultConfiguration()
			cfg.UserPW = "test-user"
			doc, err := api.ReadAndValidate(ctx, bytes.NewReader(data), cfg)
			if err != nil {
				t.Fatal(err)
			}
			created, valid := types.DateTime(doc.XRefTable.CreationDate, false)
			if doc.Title != "Factuur 日本語" || doc.Author != "Spatie" || doc.Keywords != "invoice,42" || !valid || !created.Equal(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)) {
				t.Fatalf("metadata = %q %q %q %q", doc.Title, doc.Author, doc.Keywords, doc.XRefTable.CreationDate)
			}
			want := model.PermissionsAll
			if permissions != nil {
				want = model.PermissionsNone
				if len(permissions) != 0 {
					want |= model.PermissionPrintRev2 | model.PermissionExtract
				}
			}
			if uint16(doc.E.P) != uint16(want) {
				t.Fatalf("permissions = %x, want %x", doc.E.P, want)
			}
			for _, password := range []string{"test-user", "test-owner"} {
				decrypted, err := f.Decrypt(ctx, data, password)
				if err != nil {
					t.Fatal(err)
				}
				if err := api.Validate(ctx, bytes.NewReader(decrypted), nil, nil); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestValidationCancellationAndFailure(t *testing.T) {
	f, err := pdf.NewFactory(pdf.Config{Driver: "fake", Drivers: map[string]pdf.Driver{"fake": &pdf.FakeDriver{}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []*pdf.Builder{f.HTML("x").Scale(0.09), f.HTML("x").Scale(2.01), f.HTML("x").Scale(math.NaN()), f.HTML("x").PaperSize(-1, 20, pdf.Millimeter), f.HTML("x").Margins(1, 2, -3, 4, pdf.Inch), f.HTML("x").Format("no-such-format")} {
		if _, err := b.Bytes(t.Context()); !errors.Is(err, pdf.ErrInvalid) {
			t.Fatalf("invalid input: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := f.HTML("x").Bytes(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	errRender := errors.New("renderer failed")
	b := f.HTML("x").SetDriver(pdf.DriverFunc{Name: "failure", Render: func(context.Context, pdf.Request) ([]byte, error) { return nil, errRender }})
	path := filepath.Join(t.TempDir(), "invoice.pdf")
	if err := b.Save(t.Context(), path); !errors.Is(err, errRender) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed render wrote a file")
	}
	if _, err := f.HTML("x").Driver("cloudflare").WaitUntilReady("", 0).Bytes(t.Context()); !errors.Is(err, pdf.ErrUnsupported) {
		t.Fatal(err)
	}
}

func ExampleFactory_HTML() {
	f, _ := pdf.NewFactory(pdf.Config{Driver: "fake", Drivers: map[string]pdf.Driver{"fake": &pdf.FakeDriver{}}})
	data, _ := f.HTML("<h1>Hello world</h1>").Format(pdf.A4).Bytes(context.Background())
	fmt.Println(bytes.HasPrefix(data, []byte("%PDF-")))
	// Output: true
}
