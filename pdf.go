package pdf

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	browsershot "github.com/spatie/browsershot-go"
	"go.laravel.com/mail"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

// Request contains rendered HTML, ready for a driver or queue worker.
type Request struct {
	HTML       string  `json:"html"`
	HeaderHTML string  `json:"header_html"`
	FooterHTML string  `json:"footer_html"`
	Options    Options `json:"options"`
}

// Driver renders trusted HTML. Identity must change when its settings change.
type Driver interface {
	Generate(context.Context, Request) ([]byte, error)
	Identity() string
}

// ReadinessDriver marks renderers that evaluate Options.WaitForReady.
type ReadinessDriver interface{ SupportsReadiness() bool }

// DriverFunc adapts a renderer for custom drivers and application tests.
type DriverFunc struct {
	Name      string
	Render    func(context.Context, Request) ([]byte, error)
	Readiness bool
}

func (d DriverFunc) Generate(ctx context.Context, r Request) ([]byte, error) { return d.Render(ctx, r) }
func (d DriverFunc) Identity() string                                        { return d.Name }
func (d DriverFunc) SupportsReadiness() bool                                 { return d.Readiness }

type source struct {
	html, name string
	data       any
}

// Builder is mutable and must not be shared between goroutines.
type Builder struct {
	factory              *Factory
	body, header, footer source
	options              Options
	metadata             Metadata
	encryption           *Encryption
	driver               Driver
	driverName           string
	name, disk           string
	disposition          string
	headers              http.Header
	cache                *bool
	ttl                  *time.Duration
	cacheKey             string
	processors           []PostProcessor
	customize            func(*browsershot.Browsershot)
}

func (b *Builder) WithBrowsershot(fn func(*browsershot.Browsershot)) *Builder {
	b.customize = fn
	return b
}

func (b *Builder) HTML(html string) *Builder { b.body = source{html: html}; return b }
func (b *Builder) View(name string, data any) *Builder {
	b.body = source{name: name, data: data}
	return b
}
func (b *Builder) HeaderHTML(html string) *Builder { b.header = source{html: html}; return b }
func (b *Builder) FooterHTML(html string) *Builder { b.footer = source{html: html}; return b }
func (b *Builder) HeaderView(name string, data any) *Builder {
	b.header = source{name: name, data: data}
	return b
}
func (b *Builder) FooterView(name string, data any) *Builder {
	b.footer = source{name: name, data: data}
	return b
}
func (b *Builder) Format(format Format) *Builder { b.options.Format = format; return b }
func (b *Builder) PaperSize(width, height float64, unit Unit) *Builder {
	b.options.PaperSize = &PaperSize{width, height, unit}
	return b
}
func (b *Builder) Margins(top, right, bottom, left float64, unit Unit) *Builder {
	b.options.Margins = &Margins{top, right, bottom, left, unit}
	return b
}
func (b *Builder) Orientation(o Orientation) *Builder { b.options.Orientation = o; return b }
func (b *Builder) Landscape() *Builder                { return b.Orientation(Landscape) }
func (b *Builder) Portrait() *Builder                 { return b.Orientation(Portrait) }
func (b *Builder) Scale(scale float64) *Builder       { b.options.Scale = scale; return b }
func (b *Builder) PageRanges(ranges string) *Builder  { b.options.PageRanges = ranges; return b }
func (b *Builder) Tagged() *Builder                   { b.options.Tagged = true; return b }
func (b *Builder) DocumentOutline() *Builder          { b.options.DocumentOutline = true; return b }
func (b *Builder) WaitUntilReady(expression string, timeout time.Duration) *Builder {
	if expression == "" {
		expression = "window.pdfReady === true"
	}
	b.options.WaitForReady = expression
	b.options.ReadyTimeout = timeout
	return b
}
func (b *Builder) Meta(m Metadata) *Builder { b.metadata = m; return b }
func (b *Builder) Encrypt(settings Encryption) *Builder {
	settings.Permissions = clonePermissions(settings.Permissions)
	b.encryption = &settings
	return b
}
func clonePermissions(p []Permission) []Permission {
	if p == nil {
		return nil
	}
	return append([]Permission{}, p...)
}
func (b *Builder) Driver(name string) *Builder { b.driverName = name; b.driver = nil; return b }
func (b *Builder) SetDriver(d Driver) *Builder { b.driver = d; return b }
func (b *Builder) Disk(name string) *Builder   { b.disk = name; return b }
func (b *Builder) Name(name string) *Builder {
	if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
		name += ".pdf"
	}
	b.name = name
	return b
}
func (b *Builder) Inline(name string) *Builder { b.Name(name); b.disposition = "inline"; return b }
func (b *Builder) Download(name string) *Builder {
	if name == "" {
		name = "download"
	}
	b.Name(name)
	b.disposition = "attachment"
	return b
}
func (b *Builder) Headers(headers http.Header) *Builder {
	if b.headers == nil {
		b.headers = make(http.Header)
	}
	for k, v := range headers {
		b.headers[http.CanonicalHeaderKey(k)] = append([]string(nil), v...)
	}
	return b
}
func (b *Builder) Cache(ttl time.Duration, key ...string) *Builder {
	yes := true
	b.cache = &yes
	b.ttl = &ttl
	if len(key) > 0 {
		b.cacheKey = key[0]
	}
	return b
}
func (b *Builder) DontCache() *Builder { no := false; b.cache = &no; return b }
func (b *Builder) PostProcess(p PostProcessor) *Builder {
	b.processors = append(b.processors, p)
	return b
}

// Apply replaces dynamic macros with an ordinary reusable Go function.
func (b *Builder) Apply(fn func(*Builder)) *Builder { fn(b); return b }
func (b *Builder) When(condition bool, fn func(*Builder)) *Builder {
	if condition {
		fn(b)
	}
	return b
}

func (b *Builder) RenderRequest(ctx context.Context) (Request, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, err
	}
	if err := b.options.Validate(); err != nil {
		return Request{}, err
	}
	render := func(s source) (string, error) {
		if s.name == "" {
			return s.html, nil
		}
		html, err := view.Render(ctx, s.name, s.data)
		return string(html), err
	}
	html, err := render(b.body)
	if err != nil {
		return Request{}, err
	}
	header, err := render(b.header)
	if err != nil {
		return Request{}, err
	}
	footer, err := render(b.footer)
	if err != nil {
		return Request{}, err
	}
	if html == "" {
		html = "&nbsp;"
	}
	return cloneRequest(Request{html, header, footer, b.options}), nil
}

func (b *Builder) resolveDriver() (Driver, error) {
	d := b.driver
	if d == nil {
		d = b.factory.drivers[b.driverName]
	}
	if d == nil {
		return nil, fmt.Errorf("%w: unknown driver %q", ErrInvalid, b.driverName)
	}
	if b.customize != nil {
		if _, ok := d.(BrowsershotDriver); !ok {
			if _, ok := d.(*BrowsershotDriver); !ok {
				return nil, fmt.Errorf("%w: WithBrowsershot requires the Browsershot driver", ErrUnsupported)
			}
		}
	}
	if b.options.WaitForReady != "" {
		ready, ok := d.(ReadinessDriver)
		if !ok || !ready.SupportsReadiness() {
			return nil, fmt.Errorf("%w: readiness on %s", ErrUnsupported, b.driverName)
		}
	}
	return d, nil
}

// Bytes renders, applies metadata and processors, then encrypts the PDF.
func (b *Builder) Bytes(ctx context.Context) ([]byte, error) {
	r, err := b.RenderRequest(ctx)
	if err != nil {
		return nil, err
	}
	d, err := b.resolveDriver()
	if err != nil {
		return nil, err
	}
	generate := func(ctx context.Context) ([]byte, error) {
		var data []byte
		var err error
		switch driver := d.(type) {
		case BrowsershotDriver:
			data, err = driver.generate(ctx, r, b.customize)
		case *BrowsershotDriver:
			data, err = driver.generate(ctx, r, b.customize)
		default:
			data, err = d.Generate(ctx, r)
		}
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(string(data), "%PDF-") {
			return nil, fmt.Errorf("%w: driver did not return a PDF", ErrInvalid)
		}
		if b.metadata != (Metadata{}) {
			data, err = writeMetadata(ctx, data, b.metadata)
			if err != nil {
				return nil, err
			}
		}
		for _, p := range b.processors {
			data, err = p.Process(ctx, data)
			if err != nil {
				return nil, err
			}
		}
		if b.encryption != nil {
			data, err = b.factory.encrypter.Encrypt(ctx, data, *b.encryption)
		}
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return data, nil
	}
	cache := b.factory.automaticCache
	if b.cache != nil {
		cache = *b.cache
	}
	if !cache {
		return generate(ctx)
	}
	if b.customize != nil && b.cacheKey == "" {
		return nil, fmt.Errorf("%w: customization requires an explicit cache key", ErrInvalid)
	}
	if d.Identity() == "" {
		return nil, fmt.Errorf("%w: cached PDFs require a stable driver identity", ErrInvalid)
	}
	processors := make([]string, len(b.processors))
	for i, p := range b.processors {
		processors[i] = p.Identity()
	}
	fingerprint, err := json.Marshal(struct {
		Request                Request
		Metadata               Metadata
		Encryption             *Encryption
		Driver, Encrypter, Key string
		Processors             []string
	}{r, b.metadata, b.encryption, d.Identity(), b.factory.encrypter.Identity(), b.cacheKey, processors})
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s:%x", b.factory.cachePrefix, sha256.Sum256(fingerprint))
	ttl := b.factory.cacheTTL
	if b.ttl != nil {
		ttl = *b.ttl
	}
	if ttl < 0 {
		return nil, fmt.Errorf("%w: cache lifetime must be nonnegative", ErrInvalid)
	}
	return b.factory.cache.Remember(ctx, key, ttl, generate)
}

func (b *Builder) Base64(ctx context.Context) (string, error) {
	data, err := b.Bytes(ctx)
	return base64.StdEncoding.EncodeToString(data), err
}
func (b *Builder) Save(ctx context.Context, path string) error {
	data, err := b.Bytes(ctx)
	if err != nil {
		return err
	}
	return save(ctx, b.disk, path, data)
}
func save(ctx context.Context, disk, path string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if disk != "" {
		return storage.Use(disk).Put(ctx, path, data)
	}
	return os.WriteFile(path, data, 0600)
}
func (b *Builder) Response(ctx context.Context) *web.Response {
	data, err := b.Bytes(ctx)
	if err != nil {
		return web.Fail(err)
	}
	headers := b.headers.Clone()
	if headers == nil {
		headers = make(http.Header)
	}
	if headers.Get("Content-Type") == "" {
		headers.Set("Content-Type", "application/pdf")
	}
	if headers.Get("Content-Disposition") == "" {
		disposition := b.disposition
		if disposition == "" {
			disposition = "inline"
		}
		name := b.name
		if name == "" {
			name = "document.pdf"
		}
		headers.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": name}))
	}
	return &web.Response{Status: http.StatusOK, Header: headers, Body: data}
}
func (b *Builder) Attachment(ctx context.Context) (mail.Attachment, error) {
	data, err := b.Bytes(ctx)
	if err != nil {
		return mail.Attachment{}, err
	}
	name := b.name
	if name == "" {
		name = "document.pdf"
	}
	return mail.AttachData(data, name).WithMime("application/pdf"), nil
}
func (b *Builder) Contains(ctx context.Context, text ...string) (bool, error) {
	r, err := b.RenderRequest(ctx)
	if err != nil {
		return false, err
	}
	for _, s := range text {
		if strings.Contains(r.HeaderHTML+"\n"+r.HTML+"\n"+r.FooterHTML, s) {
			return true, nil
		}
	}
	return false, nil
}

// GenerateJob holds only serializable data. A worker uses its application's configuration.
type GenerateJob struct {
	Request           Request     `json:"request"`
	Metadata          Metadata    `json:"metadata"`
	Encryption        *Encryption `json:"encryption,omitempty"`
	Path              string      `json:"path"`
	Disk              string      `json:"disk"`
	Driver            string      `json:"driver"`
	DriverIdentity    string      `json:"driver_identity"`
	EncrypterIdentity string      `json:"encrypter_identity"`
}

func (j GenerateJob) Handle(ctx context.Context) error {
	f := From(ctx)
	b := f.Builder().HTML(j.Request.HTML).HeaderHTML(j.Request.HeaderHTML).FooterHTML(j.Request.FooterHTML).Driver(j.Driver).DontCache()
	b.options = j.Request.Options
	b.metadata = j.Metadata
	b.encryption = j.Encryption
	b.disk = j.Disk
	d, err := b.resolveDriver()
	if err != nil {
		return err
	}
	if d.Identity() != j.DriverIdentity || f.encrypter.Identity() != j.EncrypterIdentity {
		return fmt.Errorf("%w: worker renderer or encrypter configuration differs from producer", ErrInvalid)
	}
	return b.Save(ctx, j.Path)
}

// Job returns the configured replacement job for chains or explicit queue dispatch.
func (b *Builder) Job(ctx context.Context, path string) (any, error) {
	if b.driver != nil || b.customize != nil || len(b.processors) != 0 {
		return nil, fmt.Errorf("%w: queued PDFs require a named driver and no per-document functions", ErrInvalid)
	}
	r, err := b.RenderRequest(ctx)
	if err != nil {
		return nil, err
	}
	d, err := b.resolveDriver()
	if err != nil {
		return nil, err
	}
	if d.Identity() == "" {
		return nil, fmt.Errorf("%w: queued PDFs require a stable driver identity", ErrInvalid)
	}
	return b.factory.jobFactory(GenerateJob{r, b.metadata, b.encryption, path, b.disk, b.driverName, d.Identity(), b.factory.encrypter.Identity()}), nil
}

func (b *Builder) SaveQueued(ctx context.Context, path string, dispatch ...*queue.PendingDispatch) (queue.JobID, error) {
	job, err := b.Job(ctx, path)
	if err != nil {
		return "", err
	}
	if len(dispatch) != 0 {
		return dispatch[0].Dispatch(ctx, job)
	}
	return queue.Dispatch(ctx, job)
}
