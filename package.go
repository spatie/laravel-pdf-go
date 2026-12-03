package pdf

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
)

// Config is applied after environment defaults, once per application.
type Config struct {
	Driver         string
	Drivers        map[string]Driver
	Defaults       func(*Builder)
	Cache          Cache
	AutomaticCache bool
	CacheTTL       time.Duration
	CachePrefix    string
	CacheStore     string
	Encrypter      Encrypter
	// JobFactory must return the same serializable job type for every input.
	JobFactory  func(GenerateJob) any
	Browsershot BrowsershotDriver
	Chrome      ChromeDriver
	Cloudflare  CloudflareDriver
	Gotenberg   GotenbergDriver
	WeasyPrint  WeasyPrintDriver
	DOMPDF      DOMPDFDriver
}

type Package struct{ configure []func(*Config) }

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

func (p *Package) Register(app *laravel.Registrar) error {
	e := app.Env()
	cfg := Config{
		Driver:         e.String("LARAVEL_PDF_DRIVER", "browsershot"),
		AutomaticCache: e.Bool("LARAVEL_PDF_CACHE_AUTOMATIC", false),
		CacheTTL:       time.Duration(e.Int("LARAVEL_PDF_CACHE_TTL", 86400)) * time.Second,
		CachePrefix:    "laravel-pdf", CacheStore: e.String("LARAVEL_PDF_CACHE_STORE", ""),
		Browsershot: BrowsershotDriver{
			NodeBinary: e.String("LARAVEL_PDF_NODE_BINARY", ""), NpmBinary: e.String("LARAVEL_PDF_NPM_BINARY", ""),
			ChromePath: e.String("LARAVEL_PDF_CHROME_PATH", ""), NodeModulesPath: e.String("LARAVEL_PDF_NODE_MODULES_PATH", ""),
			IncludePath: e.String("LARAVEL_PDF_INCLUDE_PATH", ""), BinPath: e.String("LARAVEL_PDF_BIN_PATH", ""), TempPath: e.String("LARAVEL_PDF_TEMP_PATH", ""),
			WriteOptionsToFile: e.Bool("LARAVEL_PDF_WRITE_OPTIONS_TO_FILE", true), NoSandbox: e.Bool("LARAVEL_PDF_NO_SANDBOX", false),
		},
		Chrome:     ChromeDriver{Binary: e.String("LARAVEL_PDF_CHROME_BINARY", ""), NoSandbox: e.Bool("LARAVEL_PDF_CHROME_NO_SANDBOX", false), Timeout: time.Duration(e.Int("LARAVEL_PDF_CHROME_TIMEOUT", 30000)) * time.Millisecond, UserDataDir: e.String("LARAVEL_PDF_CHROME_USER_DATA_DIR", "")},
		Cloudflare: CloudflareDriver{Token: e.String("CLOUDFLARE_API_TOKEN", ""), AccountID: e.String("CLOUDFLARE_ACCOUNT_ID", "")},
		Gotenberg:  GotenbergDriver{URL: e.String("GOTENBERG_URL", "http://localhost:3000"), Username: e.String("GOTENBERG_USERNAME", ""), Password: e.String("GOTENBERG_PASSWORD", "")},
		WeasyPrint: WeasyPrintDriver{Binary: e.String("LARAVEL_PDF_WEASYPRINT_BINARY", "weasyprint"), Timeout: 10 * time.Second},
		DOMPDF: DOMPDFDriver{
			PHP: e.String("LARAVEL_PDF_PHP_BINARY", "php"), Autoload: e.String("LARAVEL_PDF_DOMPDF_AUTOLOAD", ""),
			RemoteEnabled: e.Bool("LARAVEL_PDF_DOMPDF_REMOTE_ENABLED", false), Chroot: e.String("LARAVEL_PDF_DOMPDF_CHROOT", ""),
			FontDir: e.String("LARAVEL_PDF_DOMPDF_FONT_DIR", ""), FontCache: e.String("LARAVEL_PDF_DOMPDF_FONT_CACHE", ""),
		},
	}
	for _, fn := range p.configure {
		fn(&cfg)
	}
	f, err := NewFactory(cfg)
	if err != nil {
		return err
	}
	app.Services(f)
	app.Jobs(f.jobFactory(GenerateJob{}))
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{
			"pageBreak": PageBreak, "pageNumber": PageNumber, "totalPages": TotalPages,
			"inlinedImage": func(path string) (template.HTML, error) { return InlinedImage(ctx, path, nil) },
		}
	})
	return nil
}

// Factory is immutable after construction and safe for concurrent use when its adapters are.
type Factory struct {
	drivers        map[string]Driver
	driver         string
	defaults       func(*Builder)
	cache          Cache
	automaticCache bool
	cacheTTL       time.Duration
	cachePrefix    string
	encrypter      Encrypter
	jobFactory     func(GenerateJob) any
}

// NewFactory also works outside Laravel for HTML and local file output.
func NewFactory(cfg Config) (*Factory, error) {
	if cfg.Driver == "" {
		cfg.Driver = "browsershot"
	}
	if cfg.CacheTTL < 0 {
		return nil, fmt.Errorf("%w: cache lifetime must be nonnegative", ErrInvalid)
	}
	if cfg.CachePrefix == "" {
		cfg.CachePrefix = "laravel-pdf"
	}
	if cfg.Cache == nil {
		cfg.Cache = LaravelCache{Store: cfg.CacheStore}
	}
	if cfg.Encrypter == nil {
		cfg.Encrypter = DefaultEncrypter{}
	}
	if cfg.JobFactory == nil {
		cfg.JobFactory = func(j GenerateJob) any { return j }
	}
	drivers := map[string]Driver{"browsershot": cfg.Browsershot, "chrome": cfg.Chrome, "cloudflare": cfg.Cloudflare, "gotenberg": cfg.Gotenberg, "weasyprint": cfg.WeasyPrint, "dompdf": cfg.DOMPDF}
	for name, driver := range cfg.Drivers {
		drivers[name] = driver
	}
	if drivers[cfg.Driver] == nil {
		return nil, fmt.Errorf("%w: unknown driver %q", ErrInvalid, cfg.Driver)
	}
	return &Factory{drivers, cfg.Driver, cfg.Defaults, cfg.Cache, cfg.AutomaticCache, cfg.CacheTTL, cfg.CachePrefix, cfg.Encrypter, cfg.JobFactory}, nil
}

func From(ctx context.Context) *Factory { return laravel.ServicesOf[*Factory](ctx) }
func (f *Factory) Builder() *Builder {
	b := &Builder{factory: f, driverName: f.driver}
	if f.defaults != nil {
		f.defaults(b)
	}
	return b
}
func (f *Factory) HTML(html string) *Builder           { return f.Builder().HTML(html) }
func (f *Factory) View(name string, data any) *Builder { return f.Builder().View(name, data) }
func (f *Factory) Decrypt(ctx context.Context, data []byte, password string) ([]byte, error) {
	return f.encrypter.Decrypt(ctx, data, password)
}

type Cache interface {
	Remember(context.Context, string, time.Duration, func(context.Context) ([]byte, error)) ([]byte, error)
}
type LaravelCache struct{ Store string }

func (c LaravelCache) Remember(ctx context.Context, key string, ttl time.Duration, generate func(context.Context) ([]byte, error)) ([]byte, error) {
	if c.Store == "" {
		return cache.Remember(ctx, key, ttl, generate)
	}
	return cache.Named(ctx, c.Store).Remember(ctx, key, ttl, generate)
}

func identity(name string, settings any) string {
	data, _ := json.Marshal(settings)
	return fmt.Sprintf("%s:%x", name, sha256.Sum256(data))
}

func PageBreak() template.HTML  { return template.HTML(`<div style="page-break-after: always;"></div>`) }
func PageNumber() template.HTML { return template.HTML(`<span class="pageNumber"></span>`) }
func TotalPages() template.HTML { return template.HTML(`<span class="totalPages"></span>`) }

// InlinedImage reads trusted paths or URLs. Never pass untrusted visitor input.
func InlinedImage(ctx context.Context, path string, client *http.Client) (template.HTML, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var reader io.ReadCloser
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		if client == nil {
			client = &http.Client{Timeout: 30 * time.Second}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		if err != nil {
			return "", err
		}
		response, err := client.Do(req)
		if err != nil {
			return "", err
		}
		reader = response.Body
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			response.Body.Close()
			return "", fmt.Errorf("pdf: image request returned HTTP %d", response.StatusCode)
		}
	} else {
		file, err := os.Open(path)
		if err != nil {
			return "", err
		}
		reader = file
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, 16*1024*1024+1))
	if err != nil {
		return "", err
	}
	if len(data) > 16*1024*1024 {
		return "", fmt.Errorf("%w: image exceeds 16 MiB", ErrInvalid)
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", fmt.Errorf("%w: not an image", ErrInvalid)
	}
	return template.HTML(`<img src="data:` + mime + `;base64,` + base64.StdEncoding.EncodeToString(data) + `">`), nil
}
