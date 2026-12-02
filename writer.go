package simpleexcel

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"

	"github.com/xuri/excelize/v2"
)

// WriterOptions is applied before creating or truncating the destination.
// ODSStyles contains trusted native ODF style definitions for styles.xml.
type WriterOptions struct {
	Format        Format
	Delimiter     rune
	Enclosure     rune
	WithoutBOM    bool
	NoHeader      bool
	HeaderStyle   any
	ConfigureXLSX func(*excelize.File) error
	ODSStyles     string
	Backend       BackendFactory
}

// Writer writes rows sequentially. It is not safe for concurrent use. Always
// call Close to finalize archives and receive errors. No finalizer is installed.
type Writer struct {
	path     string
	backend  WriteBackend
	options  WriterOptions
	output   io.Closer
	first    bool
	rows     int
	closed   bool
	closeErr error
}

func writerOptions(name string, options []WriterOptions) (WriterOptions, error) {
	o := WriterOptions{}
	if len(options) > 1 {
		return o, errors.New("expected at most one WriterOptions")
	}
	if len(options) == 1 {
		o = options[0]
	}
	f, err := fileFormat(name, o.Format)
	if err != nil {
		return o, err
	}
	o.Format = f
	return o, csvOptions(&o.Delimiter, &o.Enclosure)
}

func NewWriter(path string, options ...WriterOptions) (*Writer, error) {
	o, err := writerOptions(path, options)
	if err != nil {
		return nil, err
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	w, err := newWriter(path, f, o)
	if err != nil {
		f.Close()
		return nil, err
	}
	w.output = f
	return w, nil
}

// NewStreamWriter writes to a caller-owned sink, such as http.ResponseWriter.
// The caller supplies HTTP headers and remains responsible for closing the sink.
func NewStreamWriter(name string, out io.Writer, options ...WriterOptions) (*Writer, error) {
	o, err := writerOptions(name, options)
	if err != nil {
		return nil, err
	}
	return newWriter(name, out, o)
}

func newWriter(name string, out io.Writer, o WriterOptions) (*Writer, error) {
	var b WriteBackend
	var err error
	if o.Backend != nil {
		b, err = o.Backend(out)
	} else {
		switch o.Format {
		case CSV:
			c := &csvOutput{out: bufio.NewWriter(out), delimiter: o.Delimiter, enclosure: o.Enclosure}
			if !o.WithoutBOM {
				_, err = c.out.WriteString("\ufeff")
			}
			b = c
		case XLSX:
			b, err = newXLSX(out, o.ConfigureXLSX)
		case ODS:
			b, err = newODS(out, o.ODSStyles)
		}
	}
	if err != nil {
		return nil, err
	}
	return &Writer{path: name, backend: b, options: o, first: true}, nil
}

func (w *Writer) Path() string                     { return w.path }
func (w *Writer) NumberOfRows() int                { return w.rows }
func (w *Writer) NoHeaderRow() *Writer             { w.options.NoHeader = true; return w }
func (w *Writer) SetHeaderStyle(style any) *Writer { w.options.HeaderStyle = style; return w }

// XLSX returns the native workbook and current stream for advanced layout.
// Native row writes bypass counts and automatic headers. Do not flush or close
// these handles yourself. Set stream column widths before adding any rows.
func (w *Writer) XLSX() (*excelize.File, *excelize.StreamWriter, error) {
	if w.closed {
		return nil, nil, ErrClosed
	}
	b, ok := w.backend.(*xlsxOutput)
	if !ok {
		return nil, nil, errors.New("writer is not XLSX")
	}
	return b.file, b.stream, nil
}

func (w *Writer) AddHeader(headers ...string) error {
	values := make([]any, len(headers))
	for i, s := range headers {
		values[i] = s
	}
	return w.write(values, w.options.HeaderStyle)
}

// AddRow infers a header only from the first keyed row on a sheet. Subsequent
// values retain their supplied order, matching PHP arrays rather than Go maps.
func (w *Writer) AddRow(row Row, style ...any) error {
	if w.closed {
		return ErrClosed
	}
	if len(style) > 1 {
		return errors.New("expected at most one row style")
	}
	if row.Headers != nil && len(row.Headers) != len(row.Values) {
		return errors.New("row headers and values must have equal lengths")
	}
	if w.first && !w.options.NoHeader && len(row.Headers) > 0 {
		if err := w.AddHeader(row.Headers...); err != nil {
			return err
		}
	}
	var s any
	if len(style) == 1 {
		s = style[0]
	}
	return w.write(row.Values, s)
}

func (w *Writer) write(values []any, style any) error {
	if w.closed {
		return ErrClosed
	}
	if err := w.backend.WriteRow(values, style); err != nil {
		return err
	}
	w.rows++
	w.first = false
	return nil
}

// AddRows consumes a sequence incrementally, stopping on cancellation or error.
func (w *Writer) AddRows(ctx context.Context, rows iter.Seq[Row], style ...any) error {
	for row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.AddRow(row, style...); err != nil {
			return err
		}
	}
	return ctx.Err()
}
func (w *Writer) NameCurrentSheet(name string) error {
	if w.closed {
		return ErrClosed
	}
	return w.backend.RenameSheet(name)
}
func (w *Writer) AddSheet(name string) error {
	if w.closed {
		return ErrClosed
	}
	if err := w.backend.AddSheet(name); err != nil {
		return err
	}
	w.first = true
	return nil
}

// Flush makes buffered CSV bytes available. Spreadsheet archives finalize only
// at Close. It does not call an HTTP flusher on the caller's behalf.
func (w *Writer) Flush() error {
	if w.closed {
		return ErrClosed
	}
	return w.backend.Flush()
}
func (w *Writer) Close() error {
	if w.closed {
		return w.closeErr
	}
	w.closed = true
	w.closeErr = w.backend.Close()
	if w.output != nil {
		w.closeErr = errors.Join(w.closeErr, w.output.Close())
	}
	if w.closeErr != nil {
		w.closeErr = fmt.Errorf("close %s: %w", w.path, w.closeErr)
	}
	return w.closeErr
}
