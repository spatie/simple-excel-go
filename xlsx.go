package simpleexcel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type xlsxBook struct {
	file    *excelize.File
	options ReaderOptions
}

func openXLSX(path string, options ReaderOptions) (ReadBackend, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	if options.ConfigureXLSX != nil {
		if err := options.ConfigureXLSX(f); err != nil {
			f.Close()
			return nil, err
		}
	}
	return &xlsxBook{f, options}, nil
}
func (b *xlsxBook) Close() error                  { return b.file.Close() }
func (b *xlsxBook) SheetNames() ([]string, error) { return b.file.GetSheetList(), nil }

var formatLiterals = regexp.MustCompile(`"[^"]*"|\\.|_.|\*.|\[[^\]]*\]`)

func (b *xlsxBook) value(sheet, axis, raw string, date1904 bool) (any, error) {
	if b.options.KeepFormulas {
		formula, err := b.file.GetCellFormula(sheet, axis)
		if err != nil {
			return nil, err
		}
		if formula != "" {
			return Formula("=" + strings.TrimPrefix(formula, "=")), nil
		}
	}
	typ, err := b.file.GetCellType(sheet, axis)
	if err != nil {
		return nil, err
	}
	switch typ {
	case excelize.CellTypeBool:
		return raw == "1" || raw == "TRUE", nil
	case excelize.CellTypeSharedString, excelize.CellTypeInlineString, excelize.CellTypeError, excelize.CellTypeFormula:
		return raw, nil
	case excelize.CellTypeDate:
		return time.Parse(time.RFC3339, raw)
	}
	if raw == "" {
		return "", nil
	}
	number, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return raw, nil
	}
	id, err := b.file.GetCellStyle(sheet, axis)
	if err != nil {
		return nil, err
	}
	style, err := b.file.GetStyle(id)
	if err != nil {
		return nil, err
	}
	format := ""
	if style.CustomNumFmt != nil {
		format = *style.CustomNumFmt
	}
	code := strings.ToLower(formatLiterals.ReplaceAllStringFunc(format, func(part string) string {
		switch strings.ToLower(part) {
		case "[h]", "[hh]", "[m]", "[mm]", "[s]", "[ss]":
			return part
		default:
			return ""
		}
	}))
	date := (style.NumFmt >= 14 && style.NumFmt <= 22) || (style.NumFmt >= 27 && style.NumFmt <= 36) || (style.NumFmt >= 45 && style.NumFmt <= 47) || (style.NumFmt >= 50 && style.NumFmt <= 58) || strings.ContainsAny(code, "ymdhs")
	if date {
		if b.options.PreserveDateTimeFormatting {
			return b.file.GetCellValue(sheet, axis)
		}
		if style.NumFmt == 46 || strings.Contains(code, "[h") || strings.Contains(code, "[m") || strings.Contains(code, "[s") {
			return time.Duration(number * float64(24*time.Hour)), nil
		}
		return excelize.ExcelDateToTime(number, date1904)
	}
	return number, nil
}
func (b *xlsxBook) Rows(ctx context.Context, sheet string) iter.Seq2[[]any, error] {
	return func(yield func([]any, error) bool) {
		rows, err := b.file.Rows(sheet)
		if err != nil {
			yield(nil, err)
			return
		}
		defer rows.Close()
		props, err := b.file.GetWorkbookProps()
		if err != nil {
			yield(nil, err)
			return
		}
		date1904 := props.Date1904 != nil && *props.Date1904
		index := 0
		for rows.Next() {
			if err := ctx.Err(); err != nil {
				yield(nil, err)
				return
			}
			index++
			columns, err := rows.Columns(excelize.Options{RawCellValue: true})
			if err != nil {
				yield(nil, err)
				return
			}
			values := make([]any, len(columns))
			for col, raw := range columns {
				axis, err := excelize.CoordinatesToCellName(col+1, index)
				if err != nil {
					yield(nil, err)
					return
				}
				values[col], err = b.value(sheet, axis, raw, date1904)
				if err != nil {
					yield(nil, err)
					return
				}
			}
			if !yield(values, nil) {
				return
			}
		}
		if err := rows.Error(); err != nil {
			yield(nil, err)
		}
	}
}

type xlsxOutput struct {
	file        *excelize.File
	stream      *excelize.StreamWriter
	out         io.Writer
	sheet       string
	row, sheets int
}

func newXLSX(out io.Writer, configure func(*excelize.File) error) (*xlsxOutput, error) {
	f := excelize.NewFile()
	if configure != nil {
		if err := configure(f); err != nil {
			f.Close()
			return nil, err
		}
	}
	names := f.GetSheetList()
	if len(names) != 1 {
		f.Close()
		return nil, errors.New("configure XLSX layout without adding sheets")
	}
	s, err := f.NewStreamWriter(names[0])
	if err != nil {
		f.Close()
		return nil, err
	}
	return &xlsxOutput{file: f, stream: s, out: out, sheet: names[0], sheets: 1}, nil
}
func (w *xlsxOutput) WriteRow(values []any, style any) error {
	id := 0
	if style != nil {
		var ok bool
		id, ok = style.(int)
		if !ok {
			return errors.New("XLSX style must be an Excelize style ID")
		}
	}
	cells := make([]any, len(values))
	for i, v := range values {
		if formula, ok := v.(Formula); ok {
			cells[i] = excelize.Cell{Formula: strings.TrimPrefix(string(formula), "="), StyleID: id}
		} else if id != 0 {
			cells[i] = excelize.Cell{Value: v, StyleID: id}
		} else {
			cells[i] = v
		}
	}
	axis := fmt.Sprintf("A%d", w.row+1)
	if err := w.stream.SetRow(axis, cells); err != nil {
		return err
	}
	w.row++
	return nil
}
func (w *xlsxOutput) AddSheet(name string) error {
	if name == "" {
		name = fmt.Sprintf("Sheet%d", w.sheets+1)
	}
	if _, err := w.file.GetSheetIndex(name); err != nil {
		return err
	}
	for _, existing := range w.file.GetSheetList() {
		if strings.EqualFold(existing, name) {
			return fmt.Errorf("duplicate sheet %q", name)
		}
	}
	if _, err := w.file.NewSheet(name); err != nil {
		return err
	}
	if err := w.stream.Flush(); err != nil {
		return err
	}
	s, err := w.file.NewStreamWriter(name)
	if err != nil {
		return err
	}
	w.stream = s
	w.sheet = name
	w.row = 0
	w.sheets++
	return nil
}
func (w *xlsxOutput) RenameSheet(name string) error {
	if err := w.file.SetSheetName(w.sheet, name); err != nil {
		return err
	}
	w.sheet = name
	return nil
}
func (w *xlsxOutput) Flush() error { return nil }
func (w *xlsxOutput) Close() error {
	err := w.stream.Flush()
	if err == nil {
		err = w.file.Write(w.out)
	}
	return errors.Join(err, w.file.Close())
}
