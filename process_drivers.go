package pdf

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// WeasyPrintDriver runs WeasyPrint directly. Arguments never pass through a shell.
type WeasyPrintDriver struct {
	Binary    string
	Timeout   time.Duration
	Arguments []string
}

func (d WeasyPrintDriver) Identity() string { return identity("weasyprint", d) }
func (d WeasyPrintDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	if r.Options.WaitForReady != "" || r.Options.Scale != 0 || r.Options.PageRanges != "" {
		return nil, fmt.Errorf("%w: readiness, scale and page ranges on WeasyPrint", ErrUnsupported)
	}
	dir, err := os.MkdirTemp("", "laravel-pdf-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	w, h := r.Options.dimensions()
	if r.Options.Orientation == Landscape {
		w, h = h, w
	}
	css := "@page { size: " + length(w, Inch) + " " + length(h, Inch) + ";"
	if m := r.Options.Margins; m != nil {
		css += " margin: " + length(m.Top, m.Unit) + " " + length(m.Right, m.Unit) + " " + length(m.Bottom, m.Unit) + " " + length(m.Left, m.Unit) + ";"
	}
	css += ` @top-left { content: element(pdfHeader); } @bottom-left { content: element(pdfFooter); } } .pdf-header { position: running(pdfHeader); } .pdf-footer { position: running(pdfFooter); } .pageNumber::before { content: counter(page); } .totalPages::before { content: counter(pages); }`
	stylesheet := filepath.Join(dir, "page.css")
	if err := os.WriteFile(stylesheet, []byte(css), 0600); err != nil {
		return nil, err
	}
	markup := `<div class="pdf-header">` + r.HeaderHTML + `</div><div class="pdf-footer">` + r.FooterHTML + `</div>`
	html := insertBody(r.HTML, markup)
	args := append([]string{}, d.Arguments...)
	args = append(args, "--stylesheet", stylesheet)
	if r.Options.Tagged {
		args = append(args, "--pdf-tags")
	}
	args = append(args, "-", "-")
	binary := d.Binary
	if binary == "" {
		binary = "weasyprint"
	}
	return runPDF(ctx, binary, args, []byte(html), d.Timeout)
}

// DOMPDFDriver uses an application's Composer installation of dompdf/dompdf.
// There is no native Go DOMPDF engine. Other drivers do not need PHP.
type DOMPDFDriver struct {
	PHP           string
	Autoload      string
	RemoteEnabled bool
	Chroot        string
	FontDir       string
	FontCache     string
	Timeout       time.Duration
}

//go:embed bridges/dompdf.php
var dompdfBridge string

func (d DOMPDFDriver) Identity() string { return identity("dompdf", d) }
func (d DOMPDFDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	if r.Options.WaitForReady != "" || r.Options.Scale != 0 || r.Options.PageRanges != "" || r.Options.Tagged || r.Options.DocumentOutline {
		return nil, fmt.Errorf("%w: browser-only options on DOMPDF", ErrUnsupported)
	}
	if d.Autoload == "" {
		return nil, fmt.Errorf("%w: DOMPDF requires a Composer autoloader", ErrInvalid)
	}
	if r.Options.Format == "" && r.Options.PaperSize == nil {
		r.Options.Format = A4
	}
	if d.FontCache == "" {
		d.FontCache = d.FontDir
	}
	w, h := r.Options.dimensions()
	input, err := json.Marshal(struct {
		Config        DOMPDFDriver
		Request       Request
		Width, Height float64
	}{d, r, w * 72, h * 72})
	if err != nil {
		return nil, err
	}
	binary := d.PHP
	if binary == "" {
		binary = "php"
	}
	return runPDF(ctx, binary, []string{"-r", dompdfBridge}, input, d.Timeout)
}

func insertBody(html, markup string) string {
	lower := strings.ToLower(html)
	if i := strings.Index(lower, "<body"); i >= 0 {
		if end := strings.Index(html[i:], ">"); end >= 0 {
			i += end + 1
			return html[:i] + markup + html[i:]
		}
	}
	return markup + html
}

func runPDF(ctx context.Context, binary string, args []string, input []byte, timeout time.Duration) ([]byte, error) {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = bytes.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("pdf: renderer process: %w", err)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("%PDF-")) {
		return nil, fmt.Errorf("%w: process did not return a PDF", ErrInvalid)
	}
	return out.Bytes(), nil
}
