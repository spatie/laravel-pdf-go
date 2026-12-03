package pdf

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// FakeDriver records rendered HTML and returns a valid blank one-page PDF.
// Set Config.Drivers and Config.Driver explicitly to install it in one application.
type FakeDriver struct {
	mu       sync.Mutex
	requests []Request
}

func (*FakeDriver) Identity() string        { return "fake" }
func (*FakeDriver) SupportsReadiness() bool { return true }
func (f *FakeDriver) Generate(ctx context.Context, request Request) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.requests = append(f.requests, cloneRequest(request))
	f.mu.Unlock()
	return BlankPDF(), nil
}
func (f *FakeDriver) Requests() []Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	requests := make([]Request, len(f.requests))
	for i, request := range f.requests {
		requests[i] = cloneRequest(request)
	}
	return requests
}

func cloneRequest(r Request) Request {
	if r.Options.PaperSize != nil {
		size := *r.Options.PaperSize
		r.Options.PaperSize = &size
	}
	if r.Options.Margins != nil {
		margins := *r.Options.Margins
		r.Options.Margins = &margins
	}
	return r
}

// BlankPDF is a valid blank A4 document for custom fakes.
func BlankPDF() []byte {
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << >> >>"}
	var out strings.Builder
	out.WriteString("%PDF-1.7\n")
	offsets := make([]int, len(objects))
	for i, object := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return []byte(out.String())
}
