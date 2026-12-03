// Package pdf creates PDFs from HTML and Laravel Go views.
package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var (
	ErrInvalid     = errors.New("pdf: invalid input")
	ErrUnsupported = errors.New("pdf: unsupported option")
)

type Format string

const (
	Letter  Format = "letter"
	Legal   Format = "legal"
	Tabloid Format = "tabloid"
	Ledger  Format = "ledger"
	A0      Format = "a0"
	A1      Format = "a1"
	A2      Format = "a2"
	A3      Format = "a3"
	A4      Format = "a4"
	A5      Format = "a5"
	A6      Format = "a6"
)

type Unit string

const (
	Millimeter Unit = "mm"
	Centimeter Unit = "cm"
	Inch       Unit = "in"
	Pixel      Unit = "px"
	Point      Unit = "pt"
)

func (u Unit) inches(n float64) float64 {
	switch u {
	case Centimeter:
		return n / 2.54
	case Inch:
		return n
	case Pixel:
		return n / 96
	case Point:
		return n / 72
	default:
		return n / 25.4
	}
}

func (u Unit) valid() bool {
	return u == Millimeter || u == Centimeter || u == Inch || u == Pixel || u == Point
}

type Orientation string

const (
	Portrait  Orientation = "portrait"
	Landscape Orientation = "landscape"
)

type PaperSize struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Unit   Unit    `json:"unit"`
}

type Margins struct {
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
	Left   float64 `json:"left"`
	Unit   Unit    `json:"unit"`
}

// Options is serializable rendering input. Zero values keep engine defaults.
type Options struct {
	Format          Format        `json:"format"`
	PaperSize       *PaperSize    `json:"paper_size,omitempty"`
	Margins         *Margins      `json:"margins,omitempty"`
	Orientation     Orientation   `json:"orientation"`
	Scale           float64       `json:"scale"`
	PageRanges      string        `json:"page_ranges"`
	Tagged          bool          `json:"tagged"`
	DocumentOutline bool          `json:"document_outline"`
	WaitForReady    string        `json:"wait_for_ready"`
	ReadyTimeout    time.Duration `json:"-"`
}

// MarshalJSON represents durations as nanoseconds in both JSON implementations.
func (o Options) MarshalJSON() ([]byte, error) {
	type fields Options
	return json.Marshal(struct {
		fields
		ReadyTimeout int64 `json:"ready_timeout"`
	}{fields(o), int64(o.ReadyTimeout)})
}

func (o *Options) UnmarshalJSON(data []byte) error {
	type fields Options
	var value struct {
		fields
		ReadyTimeout int64 `json:"ready_timeout"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = Options(value.fields)
	o.ReadyTimeout = time.Duration(value.ReadyTimeout)
	return nil
}

var sizes = map[Format][2]float64{
	Letter: {8.5, 11}, Legal: {8.5, 14}, Tabloid: {11, 17}, Ledger: {17, 11},
	A0: {33.1, 46.8}, A1: {23.4, 33.1}, A2: {16.54, 23.4}, A3: {11.7, 16.54},
	A4: {8.27, 11.7}, A5: {5.83, 8.27}, A6: {4.13, 5.83},
}

func (o Options) dimensions() (float64, float64) {
	if s := o.PaperSize; s != nil {
		return s.Unit.inches(s.Width), s.Unit.inches(s.Height)
	}
	s, ok := sizes[Format(strings.ToLower(string(o.Format)))]
	if !ok {
		s = sizes[Letter]
	}
	return s[0], s[1]
}

func (o Options) Validate() error {
	if o.Format != "" {
		if _, ok := sizes[Format(strings.ToLower(string(o.Format)))]; !ok {
			return fmt.Errorf("%w: unknown format %q", ErrInvalid, o.Format)
		}
	}
	if o.Orientation != "" && o.Orientation != Portrait && o.Orientation != Landscape {
		return fmt.Errorf("%w: unknown orientation", ErrInvalid)
	}
	valid := func(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
	if s := o.PaperSize; s != nil {
		if !s.Unit.valid() || !valid(s.Width) || !valid(s.Height) || s.Width <= 0 || s.Height <= 0 {
			return fmt.Errorf("%w: paper size must be positive with a known unit", ErrInvalid)
		}
	}
	if m := o.Margins; m != nil {
		if !m.Unit.valid() {
			return fmt.Errorf("%w: unknown margin unit", ErrInvalid)
		}
		for _, n := range []float64{m.Top, m.Right, m.Bottom, m.Left} {
			if !valid(n) || n < 0 {
				return fmt.Errorf("%w: margins must be nonnegative", ErrInvalid)
			}
		}
	}
	if !valid(o.Scale) || o.Scale != 0 && (o.Scale < 0.1 || o.Scale > 2) {
		return fmt.Errorf("%w: scale must be between 0.1 and 2", ErrInvalid)
	}
	if o.ReadyTimeout < 0 {
		return fmt.Errorf("%w: negative readiness timeout", ErrInvalid)
	}
	return nil
}

type Metadata struct {
	Title        string `json:"title"`
	Author       string `json:"author"`
	Subject      string `json:"subject"`
	Keywords     string `json:"keywords"`
	Creator      string `json:"creator"`
	CreationDate string `json:"creation_date"`
}

type Permission string

const (
	Annotate            Permission = "annot-forms"
	Assemble            Permission = "assemble"
	Copy                Permission = "copy"
	Extract             Permission = "extract"
	FillForms           Permission = "fill-forms"
	Modify              Permission = "modify"
	Print               Permission = "print"
	PrintHighResolution Permission = "print-high"
)

// Encryption grants all permissions when Permissions is nil, none when empty.
// Queue backends and caches must protect serialized passwords and PDF content.
type Encryption struct {
	UserPassword  string       `json:"user_password"`
	OwnerPassword string       `json:"owner_password"`
	Permissions   []Permission `json:"permissions,omitzero"`
}
