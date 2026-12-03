package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type CloudflareDriver struct {
	Token     string
	AccountID string
	// Endpoint overrides the API URL, for proxies and tests.
	Endpoint string
	Client   *http.Client
}

func (d CloudflareDriver) Identity() string {
	return identity("cloudflare", []string{d.AccountID, d.Token, d.Endpoint})
}
func (d CloudflareDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	if r.Options.WaitForReady != "" {
		return nil, fmt.Errorf("%w: readiness on Cloudflare", ErrUnsupported)
	}
	if d.Token == "" || d.AccountID == "" {
		return nil, fmt.Errorf("%w: Cloudflare token and account ID are required", ErrInvalid)
	}
	options := browserOptions(r)
	if s := r.Options.PaperSize; s != nil {
		delete(options, "width")
		delete(options, "height")
		r.HTML = "<style>@page { size: " + length(s.Width, s.Unit) + " " + length(s.Height, s.Unit) + "; }</style>" + r.HTML
		options["preferCSSPageSize"] = true
	}
	data, err := json.Marshal(map[string]any{"html": r.HTML, "pdfOptions": options})
	if err != nil {
		return nil, err
	}
	endpoint := d.Endpoint
	if endpoint == "" {
		endpoint = "https://api.cloudflare.com/client/v4/accounts/" + url.PathEscape(d.AccountID) + "/browser-rendering/pdf"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+d.Token)
	req.Header.Set("Content-Type", "application/json")
	return requestPDF(req, d.Client)
}

type GotenbergDriver struct {
	URL      string
	Username string
	Password string
	Client   *http.Client
}

func (d GotenbergDriver) Identity() string {
	return identity("gotenberg", []string{d.URL, d.Username, d.Password})
}
func (GotenbergDriver) SupportsReadiness() bool { return true }
func (d GotenbergDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	if r.Options.WaitForReady != "" {
		timeout := r.Options.ReadyTimeout
		if timeout == 0 {
			timeout = 30 * time.Second
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, file := range []struct{ name, contents string }{{"index.html", r.HTML}, {"header.html", r.HeaderHTML}, {"footer.html", r.FooterHTML}} {
		if file.name != "index.html" && file.contents == "" {
			continue
		}
		part, err := form.CreateFormFile("files", file.name)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(part, file.contents); err != nil {
			return nil, err
		}
	}
	w, h := r.Options.dimensions()
	fields := map[string]string{"printBackground": "true", "paperWidth": length(w, Inch), "paperHeight": length(h, Inch)}
	if m := r.Options.Margins; m != nil {
		fields["marginTop"] = length(m.Top, m.Unit)
		fields["marginRight"] = length(m.Right, m.Unit)
		fields["marginBottom"] = length(m.Bottom, m.Unit)
		fields["marginLeft"] = length(m.Left, m.Unit)
	}
	if r.Options.Orientation == Landscape {
		fields["landscape"] = "true"
	}
	if r.Options.Scale != 0 {
		fields["scale"] = strconv.FormatFloat(r.Options.Scale, 'f', -1, 64)
	}
	if r.Options.PageRanges != "" {
		fields["nativePageRanges"] = r.Options.PageRanges
	}
	if r.Options.Tagged {
		fields["generateTaggedPdf"] = "true"
	}
	if r.Options.DocumentOutline {
		fields["generateDocumentOutline"] = "true"
	}
	if r.Options.WaitForReady != "" {
		fields["waitForExpression"] = r.Options.WaitForReady
	}
	for k, v := range fields {
		if err := form.WriteField(k, v); err != nil {
			return nil, err
		}
	}
	if err := form.Close(); err != nil {
		return nil, err
	}
	endpoint := d.URL
	if endpoint == "" {
		endpoint = "http://localhost:3000"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/forms/chromium/convert/html", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	if d.Username != "" || d.Password != "" {
		req.SetBasicAuth(d.Username, d.Password)
	}
	return requestPDF(req, d.Client)
}

func length(value float64, unit Unit) string {
	return strconv.FormatFloat(value, 'f', -1, 64) + string(unit)
}

func browserOptions(r Request) map[string]any {
	o := r.Options
	options := map[string]any{"printBackground": true}
	if o.Format != "" {
		options["format"] = strings.ToLower(string(o.Format))
	}
	if s := o.PaperSize; s != nil {
		options["width"] = length(s.Width, s.Unit)
		options["height"] = length(s.Height, s.Unit)
	}
	if m := o.Margins; m != nil {
		options["margin"] = map[string]string{"top": length(m.Top, m.Unit), "right": length(m.Right, m.Unit), "bottom": length(m.Bottom, m.Unit), "left": length(m.Left, m.Unit)}
	}
	if o.Orientation == Landscape {
		options["landscape"] = true
	}
	if o.Scale != 0 {
		options["scale"] = o.Scale
	}
	if o.PageRanges != "" {
		options["pageRanges"] = o.PageRanges
	}
	options["tagged"] = o.Tagged
	options["outline"] = o.DocumentOutline
	if r.HeaderHTML != "" || r.FooterHTML != "" {
		options["displayHeaderFooter"] = true
		options["headerTemplate"] = "<span></span>"
		options["footerTemplate"] = "<span></span>"
		if r.HeaderHTML != "" {
			options["headerTemplate"] = r.HeaderHTML
		}
		if r.FooterHTML != "" {
			options["footerTemplate"] = r.FooterHTML
		}
	}
	return options
}

// HTTPError intentionally omits provider bodies, which can contain HTML and credentials.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string {
	return fmt.Sprintf("pdf: renderer returned HTTP %d", e.StatusCode)
}
func requestPDF(req *http.Request, client *http.Client) ([]byte, error) {
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, &HTTPError{response.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 64*1024*1024+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 64*1024*1024 {
		return nil, fmt.Errorf("%w: response exceeds 64 MiB", ErrInvalid)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, fmt.Errorf("%w: renderer did not return a PDF", ErrInvalid)
	}
	return data, nil
}
