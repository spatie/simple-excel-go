package simpleexcel

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"
)

func csvOptions(delimiter, enclosure *rune) error {
	if *delimiter == 0 {
		*delimiter = ','
	}
	if *enclosure == 0 {
		*enclosure = '"'
	}
	for _, c := range []rune{*delimiter, *enclosure} {
		if !utf8.ValidRune(c) || c == '\r' || c == '\n' || c == 0 || c == utf8.RuneError {
			return errors.New("invalid CSV delimiter or enclosure")
		}
	}
	if *delimiter == *enclosure {
		return errors.New("CSV delimiter and enclosure must differ")
	}
	return nil
}

type csvBook struct {
	file    *os.File
	input   *bufio.Reader
	options ReaderOptions
}

func openCSV(path string, options ReaderOptions) (ReadBackend, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var input io.Reader = f
	if options.Encoding != "" {
		enc, err := htmlindex.Get(options.Encoding)
		if err != nil {
			f.Close()
			return nil, err
		}
		input = transform.NewReader(f, enc.NewDecoder())
	}
	b := &csvBook{file: f, input: bufio.NewReader(input), options: options}
	c, _, err := b.input.ReadRune()
	if err == nil && c != '\ufeff' {
		b.input.UnreadRune()
	}
	if err != nil && err != io.EOF {
		f.Close()
		return nil, err
	}
	return b, nil
}
func (b *csvBook) Close() error                  { return b.file.Close() }
func (b *csvBook) SheetNames() ([]string, error) { return []string{"Sheet1"}, nil }
func (b *csvBook) Rows(ctx context.Context, _ string) iter.Seq2[[]any, error] {
	return func(yield func([]any, error) bool) {
		for {
			if err := ctx.Err(); err != nil {
				yield(nil, err)
				return
			}
			row, err := csvRecord(b.input, b.options.Delimiter, b.options.Enclosure)
			if err == io.EOF {
				return
			}
			if !yield(row, err) || err != nil {
				return
			}
		}
	}
}

// csvRecord accepts doubled enclosures and multiline fields, retaining blank
// physical records so PreserveEmptyRows works for CSV as well as spreadsheets.
func csvRecord(input *bufio.Reader, delimiter, enclosure rune) ([]any, error) {
	var fields []any
	var field strings.Builder
	quoted, ended, started := false, false, false
	for {
		c, _, err := input.ReadRune()
		if err != nil {
			if err != io.EOF {
				return nil, err
			}
			if quoted {
				return nil, errors.New("unterminated quoted CSV field")
			}
			if !started {
				return nil, io.EOF
			}
			return append(fields, field.String()), nil
		}
		started = true
		if quoted {
			if c == enclosure {
				next, _, err := input.ReadRune()
				if err == nil && next == enclosure {
					field.WriteRune(c)
					continue
				}
				if err != nil && err != io.EOF {
					return nil, err
				}
				if err == nil {
					input.UnreadRune()
				}
				quoted = false
				ended = true
			} else {
				field.WriteRune(c)
			}
			continue
		}
		switch c {
		case delimiter:
			fields = append(fields, field.String())
			field.Reset()
			ended = false
		case '\n', '\r':
			if c == '\r' {
				next, _, err := input.ReadRune()
				if err == nil && next != '\n' {
					input.UnreadRune()
				} else if err != nil && err != io.EOF {
					return nil, err
				}
			}
			return append(fields, field.String()), nil
		case enclosure:
			if field.Len() != 0 || ended {
				return nil, errors.New("unexpected enclosure in CSV field")
			}
			quoted = true
		default:
			if ended {
				return nil, errors.New("unexpected text after CSV enclosure")
			}
			field.WriteRune(c)
		}
	}
}

type csvOutput struct {
	out                  *bufio.Writer
	delimiter, enclosure rune
}

func (w *csvOutput) WriteRow(values []any, _ any) error {
	fields := make([]string, len(values))
	for i, v := range values {
		if v == nil {
			continue
		}
		s := fmt.Sprint(v)
		if strings.ContainsAny(s, string(w.delimiter)+string(w.enclosure)+"\n\r") || strings.HasPrefix(s, " ") || (len(values) == 1 && s == "") {
			q := string(w.enclosure)
			s = q + strings.ReplaceAll(s, q, q+q) + q
		}
		fields[i] = s
	}
	_, err := w.out.WriteString(strings.Join(fields, string(w.delimiter)) + "\n")
	return err
}
func (w *csvOutput) AddSheet(string) error    { return errors.New("CSV does not support multiple sheets") }
func (w *csvOutput) RenameSheet(string) error { return errors.New("CSV does not support sheet names") }
func (w *csvOutput) Flush() error             { return w.out.Flush() }
func (w *csvOutput) Close() error             { return w.Flush() }
