package pdf

import (
	"context"
	"encoding/base64"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// ChromeDriver controls Chrome directly, without Node.js or PHP.
type ChromeDriver struct {
	Binary      string
	NoSandbox   bool
	Timeout     time.Duration
	UserDataDir string
	Flags       map[string]any
	Environment []string
}

func (d ChromeDriver) Identity() string      { return identity("chrome", d) }
func (ChromeDriver) SupportsReadiness() bool { return true }
func (d ChromeDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	timeout := d.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	if d.Binary != "" {
		opts = append(opts, chromedp.ExecPath(d.Binary))
	}
	if d.NoSandbox {
		opts = append(opts, chromedp.NoSandbox)
	}
	if d.UserDataDir != "" {
		opts = append(opts, chromedp.UserDataDir(d.UserDataDir))
	}
	if len(d.Environment) != 0 {
		opts = append(opts, chromedp.Env(d.Environment...))
	}
	for k, v := range d.Flags {
		opts = append(opts, chromedp.Flag(k, v))
	}
	allocated, stop := chromedp.NewExecAllocator(ctx, opts...)
	defer stop()
	browser, close := chromedp.NewContext(allocated)
	defer close()
	if err := chromedp.Do(browser, chromedp.Navigate("data:text/html;base64,"+base64.StdEncoding.EncodeToString([]byte(r.HTML)))); err != nil {
		return nil, err
	}
	if r.Options.WaitForReady != "" {
		t := r.Options.ReadyTimeout
		if t == 0 {
			t = 30 * time.Second
		}
		if _, err := chromedp.Run(browser, chromedp.Poll[bool]("(() => { try { return Boolean("+r.Options.WaitForReady+"); } catch { return false; } })()", chromedp.WithPollingTimeout(t))); err != nil {
			return nil, err
		}
	}
	return chromedp.Run(browser, chromedp.PrintToPDF(func(p *page.PrintToPDFParams) {
		yes := true
		landscape := r.Options.Orientation == Landscape
		p.PrintBackground = &yes
		p.Landscape = &landscape
		p.PaperWidth, p.PaperHeight = r.Options.dimensions()
		p.Scale = r.Options.Scale
		p.PageRanges = r.Options.PageRanges
		p.GenerateTaggedPDF = &r.Options.Tagged
		p.GenerateDocumentOutline = &r.Options.DocumentOutline
		if m := r.Options.Margins; m != nil {
			top, right, bottom, left := m.Unit.inches(m.Top), m.Unit.inches(m.Right), m.Unit.inches(m.Bottom), m.Unit.inches(m.Left)
			p.MarginTop = &top
			p.MarginRight = &right
			p.MarginBottom = &bottom
			p.MarginLeft = &left
		}
		if r.HeaderHTML != "" || r.FooterHTML != "" {
			p.DisplayHeaderFooter = &yes
			p.HeaderTemplate = "<span></span>"
			p.FooterTemplate = "<span></span>"
			if r.HeaderHTML != "" {
				p.HeaderTemplate = r.HeaderHTML
			}
			if r.FooterHTML != "" {
				p.FooterTemplate = r.FooterHTML
			}
		}
	}))
}
