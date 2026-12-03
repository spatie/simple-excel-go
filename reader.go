package simpleexcel

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/xuri/excelize/v2"
)

// ReaderOptions configures formats and extension points before files open.
// Open replaces the built-in engine. ConfigureXLSX customizes each opened file.
type ReaderOptions struct {
	Format                     Format
	Delimiter                  rune
	Enclosure                  rune
	Encoding                   string
	PreserveEmptyRows          bool
	KeepFormulas               bool
	PreserveDateTimeFormatting bool
	ConfigureXLSX              func(*excelize.File) error
	Open                       func(string, ReaderOptions) (ReadBackend, error)
}

// Reader stores reusable query settings. Do not mutate it during iteration.
// Each Rows call opens and closes its own resources, including on early break.
type Reader struct {
	path                   string
	options                ReaderOptions
	noHeader               bool
	headers                []string
	headerRow, skip        int
	limit                  *int
	sheet                  int
	sheetName              string
	trimHeader, trimValues *string
	snake                  bool
	headerFormatter        func(string) string
	valueFormatter         func(any, string) any
}

func NewReader(path string, options ...ReaderOptions) (*Reader, error) {
	o := ReaderOptions{}
	if len(options) > 1 {
		return nil, errors.New("expected at most one ReaderOptions")
	}
	if len(options) == 1 {
		o = options[0]
	}
	f, err := fileFormat(path, o.Format)
	if err != nil {
		return nil, err
	}
	o.Format = f
	if err := csvOptions(&o.Delimiter, &o.Enclosure); err != nil {
		return nil, err
	}
	return &Reader{path: path, options: o, sheet: 1}, nil
}

func (r *Reader) Path() string         { return r.path }
func (r *Reader) NoHeaderRow() *Reader { r.noHeader = true; return r }
func (r *Reader) UseHeaders(headers ...string) *Reader {
	r.headers = append([]string{}, headers...)
	return r
}

// HeaderOnRow uses a zero-based index after empty-row filtering.
func (r *Reader) HeaderOnRow(index int) *Reader { r.headerRow = index; return r }
func (r *Reader) Skip(count int) *Reader        { r.skip = count; return r }
func (r *Reader) Take(count int) *Reader        { r.limit = &count; return r }

// FromSheet selects a one-based sheet index.
func (r *Reader) FromSheet(index int) *Reader                       { r.sheet = index; r.sheetName = ""; return r }
func (r *Reader) FromSheetName(name string) *Reader                 { r.sheetName = name; r.sheet = 0; return r }
func (r *Reader) HeadersToSnakeCase() *Reader                       { r.snake = true; return r }
func (r *Reader) FormatHeadersUsing(fn func(string) string) *Reader { r.headerFormatter = fn; return r }

// FormatValuesUsing receives the header or a decimal column index without headers.
func (r *Reader) FormatValuesUsing(fn func(any, string) any) *Reader { r.valueFormatter = fn; return r }
func (r *Reader) TrimHeaderRow(characters ...string) *Reader {
	s := trimCharacters(characters)
	r.trimHeader = &s
	return r
}
func (r *Reader) TrimValues(characters ...string) *Reader {
	s := trimCharacters(characters)
	r.trimValues = &s
	return r
}

func trimCharacters(characters []string) string {
	if len(characters) == 0 {
		return " \t\n\r\x00\v"
	}
	runes := []rune(characters[0])
	var b strings.Builder
	for i := 0; i < len(runes); i++ {
		if i+3 < len(runes) && runes[i+1] == '.' && runes[i+2] == '.' && runes[i+3] >= runes[i] {
			for c := runes[i]; c <= runes[i+3]; c++ {
				b.WriteRune(c)
			}
			i += 3
		} else {
			b.WriteRune(runes[i])
		}
	}
	return b.String()
}

func snakeCase(s string) string {
	runes := []rune(strings.TrimSpace(s))
	var b strings.Builder
	for i, c := range runes {
		if i > 0 {
			p := runes[i-1]
			if (unicode.IsDigit(p) && unicode.IsLetter(c)) || (unicode.IsLetter(p) && unicode.IsDigit(c)) || (unicode.IsLower(p) && unicode.IsUpper(c)) {
				b.WriteByte('_')
			}
		}
		if c == ' ' {
			c = '_'
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}

func (r *Reader) open() (ReadBackend, error) {
	if r.headerRow < 0 || r.skip < 0 || (r.limit != nil && *r.limit < 0) {
		return nil, errors.New("header, skip and take must not be negative")
	}
	if r.options.Open != nil {
		return r.options.Open(r.path, r.options)
	}
	switch r.options.Format {
	case CSV:
		return openCSV(r.path, r.options)
	case XLSX:
		return openXLSX(r.path, r.options)
	case ODS:
		return openODS(r.path, r.options)
	}
	return nil, ErrUnsupportedFormat
}

func (r *Reader) SheetNames() ([]string, error) {
	b, err := r.open()
	if err != nil {
		return nil, err
	}
	names, err := b.SheetNames()
	return names, errors.Join(err, b.Close())
}
func (r *Reader) HasSheet(name string) (bool, error) {
	names, err := r.SheetNames()
	if err != nil {
		return false, err
	}
	for _, n := range names {
		if name == n {
			return true, nil
		}
	}
	return false, nil
}

func (r *Reader) selected(b ReadBackend) (string, error) {
	names, err := b.SheetNames()
	if err != nil {
		return "", err
	}
	if r.sheetName != "" {
		for _, name := range names {
			if name == r.sheetName {
				return name, nil
			}
		}
	} else if r.sheet >= 1 && r.sheet <= len(names) {
		return names[r.sheet-1], nil
	}
	return "", fmt.Errorf("%w: index %d, name %q", ErrSheetNotFound, r.sheet, r.sheetName)
}

func emptyRow(values []any) bool {
	for _, v := range values {
		if v != nil && v != "" {
			return false
		}
	}
	return true
}

func (r *Reader) processHeaders(values []any) []string {
	headers := make([]string, len(values))
	for i, v := range values {
		s := ""
		if v != nil {
			s = fmt.Sprint(v)
		}
		if r.trimHeader != nil {
			s = strings.Trim(s, *r.trimHeader)
		}
		if r.snake {
			s = snakeCase(s)
		}
		if r.headerFormatter != nil {
			s = r.headerFormatter(s)
		}
		headers[i] = s
	}
	return headers
}

func (r *Reader) OriginalHeaders(ctx context.Context) ([]string, error) {
	if r.noHeader {
		return nil, nil
	}
	b, err := r.open()
	if err != nil {
		return nil, err
	}
	name, err := r.selected(b)
	var result []string
	if err == nil {
		index := 0
		for values, rowErr := range b.Rows(ctx, name) {
			if rowErr != nil {
				err = rowErr
				break
			}
			if !r.options.PreserveEmptyRows && emptyRow(values) {
				continue
			}
			if index == r.headerRow {
				result = r.processHeaders(values)
				break
			}
			index++
		}
	}
	return result, errors.Join(err, b.Close())
}
func (r *Reader) Headers(ctx context.Context) ([]string, error) {
	if r.headers != nil {
		return append([]string{}, r.headers...), nil
	}
	return r.OriginalHeaders(ctx)
}

// Rows yields ordered rows and at most one terminal error. Breaking the range
// closes the file immediately. Cancellation is checked between rows.
func (r *Reader) Rows(ctx context.Context) iter.Seq2[Row, error] {
	return func(yield func(Row, error) bool) {
		if err := ctx.Err(); err != nil {
			yield(Row{}, err)
			return
		}
		b, err := r.open()
		if err != nil {
			yield(Row{}, err)
			return
		}
		defer b.Close()
		name, err := r.selected(b)
		if err != nil {
			yield(Row{}, err)
			return
		}
		var headers []string
		index, skipped, count := 0, 0, 0
		if r.noHeader {
			headers = r.headers
		}
		if r.limit != nil && *r.limit == 0 {
			return
		}
		for values, err := range b.Rows(ctx, name) {
			if err != nil {
				yield(Row{}, err)
				return
			}
			if err := ctx.Err(); err != nil {
				yield(Row{}, err)
				return
			}
			if !r.options.PreserveEmptyRows && emptyRow(values) {
				continue
			}
			if !r.noHeader && index <= r.headerRow {
				if index == r.headerRow {
					headers = r.processHeaders(values)
					if r.headers != nil {
						headers = r.headers
					}
				}
				index++
				continue
			}
			if skipped < r.skip {
				skipped++
				continue
			}
			if headers != nil {
				padded := make([]any, len(headers))
				for i := range padded {
					padded[i] = ""
					if i < len(values) && values[i] != nil {
						padded[i] = values[i]
					}
				}
				values = padded
			} else {
				values = slices.Clone(values)
			}
			for i, v := range values {
				if text, ok := v.(string); ok && r.trimValues != nil {
					v = strings.Trim(text, *r.trimValues)
				}
				if r.valueFormatter != nil {
					key := strconv.Itoa(i)
					if headers != nil {
						key = headers[i]
					}
					v = r.valueFormatter(v, key)
				}
				values[i] = v
			}
			if !yield(Row{Headers: append([]string(nil), headers...), Values: values}, nil) {
				return
			}
			count++
			if r.limit != nil && count >= *r.limit {
				return
			}
		}
	}
}
