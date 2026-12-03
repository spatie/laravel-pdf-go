package pdf

import (
	"context"
	"time"

	browsershot "github.com/spatie/browsershot-go"
)

// BrowsershotDriver uses the released Node/Puppeteer backend.
type BrowsershotDriver struct {
	NodeBinary         string
	NpmBinary          string
	ChromePath         string
	NodeModulesPath    string
	IncludePath        string
	BinPath            string
	TempPath           string
	WriteOptionsToFile bool
	NoSandbox          bool
	Timeout            time.Duration
	ConfigurationKey   string
	Customize          func(*browsershot.Browsershot) `json:"-"`
}

func (d BrowsershotDriver) Identity() string {
	if d.Customize != nil && d.ConfigurationKey == "" {
		return ""
	}
	return identity("browsershot", d)
}
func (BrowsershotDriver) SupportsReadiness() bool { return true }
func (d BrowsershotDriver) Generate(ctx context.Context, r Request) ([]byte, error) {
	return d.generate(ctx, r, nil)
}

func (d BrowsershotDriver) generate(ctx context.Context, r Request, customize func(*browsershot.Browsershot)) ([]byte, error) {
	if err := r.Options.Validate(); err != nil {
		return nil, err
	}
	b := browsershot.HTML(r.HTML).ShowBackground()
	if r.HeaderHTML != "" || r.FooterHTML != "" {
		b.ShowBrowserHeaderAndFooter().HideHeader().HideFooter()
		if r.HeaderHTML != "" {
			b.HeaderHTML(r.HeaderHTML)
		}
		if r.FooterHTML != "" {
			b.FooterHTML(r.FooterHTML)
		}
	}
	if m := r.Options.Margins; m != nil {
		b.Margins(m.Unit.inches(m.Top), m.Unit.inches(m.Right), m.Unit.inches(m.Bottom), m.Unit.inches(m.Left), "in")
	}
	if r.Options.Format != "" && r.Options.PaperSize == nil {
		b.Format(string(r.Options.Format))
	}
	if s := r.Options.PaperSize; s != nil {
		b.PaperSize(s.Unit.inches(s.Width), s.Unit.inches(s.Height), "in")
	}
	b.Landscape(r.Options.Orientation == Landscape)
	if r.Options.Scale != 0 {
		b.Scale(r.Options.Scale)
	}
	if r.Options.PageRanges != "" {
		b.Pages(r.Options.PageRanges)
	}
	if r.Options.Tagged {
		b.TaggedPDF()
	}
	if r.Options.DocumentOutline {
		b.SetOption("outline", true)
	}
	if r.Options.WaitForReady != "" {
		timeout := r.Options.ReadyTimeout
		if timeout == 0 {
			timeout = 30 * time.Second
		}
		b.WaitForFunction(r.Options.WaitForReady).SetOption("functionTimeout", timeout.Milliseconds())
	}
	if d.NodeBinary != "" {
		b.SetNodeBinary(d.NodeBinary)
	}
	if d.NpmBinary != "" {
		b.SetNpmBinary(d.NpmBinary)
	}
	if d.ChromePath != "" {
		b.SetChromePath(d.ChromePath)
	}
	if d.NodeModulesPath != "" {
		b.SetNodeModulePath(d.NodeModulesPath)
	}
	if d.IncludePath != "" {
		b.SetIncludePath(d.IncludePath)
	}
	if d.BinPath != "" {
		b.SetBinPath(d.BinPath)
	}
	if d.TempPath != "" {
		b.SetCustomTempPath(d.TempPath)
	}
	if d.WriteOptionsToFile {
		b.WriteOptionsToFile()
	}
	if d.NoSandbox {
		b.NoSandbox()
	}
	if d.Timeout != 0 {
		b.Timeout(d.Timeout)
	}
	if d.Customize != nil {
		d.Customize(b)
	}
	if customize != nil {
		customize(b)
	}
	return b.PDF(ctx)
}
