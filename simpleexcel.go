// Package simpleexcel reads and writes CSV, XLSX and ODS files.
package simpleexcel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"path/filepath"
	"strings"
)

// Format identifies a supported file format.
type Format string

const (
	CSV  Format = "csv"
	XLSX Format = "xlsx"
	ODS  Format = "ods"
)

var (
	ErrUnsupportedFormat = errors.New("unsupported spreadsheet format")
	ErrSheetNotFound     = errors.New("sheet not found")
	ErrClosed            = errors.New("writer is closed")
)

func fileFormat(path string, format Format) (Format, error) {
	if format == "" {
		format = Format(strings.ToLower(strings.TrimPrefix(filepath.Ext(path), ".")))
	}
	switch format {
	case CSV, XLSX, ODS:
		return format, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedFormat, format)
	}
}

// Formula explicitly marks a formula. Ordinary strings are written as text.
type Formula string

// Row keeps column order, including duplicate and empty headers. Values are
// strings, float64, bool, time.Time, time.Duration or Formula. CSV uses strings.
// Headers is nil for positional rows. Get returns the last duplicate's value.
type Row struct {
	Headers []string
	Values  []any
}

func (r Row) Get(header string) (any, bool) {
	for i := len(r.Headers) - 1; i >= 0; i-- {
		if r.Headers[i] == header && i < len(r.Values) {
			return r.Values[i], true
		}
	}
	return nil, false
}

// ReadBackend permits replacing the format engine. Rows must stop when yield
// returns false. Each query opens a new backend and closes it after iteration.
// A backend may reuse its values slice after yield returns. Reader copies it.
type ReadBackend interface {
	SheetNames() ([]string, error)
	Rows(context.Context, string) iter.Seq2[[]any, error]
	Close() error
}

// WriteBackend permits replacing output engines, including their layout rules.
// Style is interpreted by the backend. Built-in XLSX accepts an Excelize style ID,
// ODS accepts a style name, and CSV ignores styles.
type WriteBackend interface {
	WriteRow([]any, any) error
	AddSheet(string) error
	RenameSheet(string) error
	Flush() error
	Close() error
}

// BackendFactory creates a writer on the supplied output without owning it.
type BackendFactory func(io.Writer) (WriteBackend, error)
