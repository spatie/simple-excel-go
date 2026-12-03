package simpleexcel_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	excel "github.com/spatie/simple-excel-go"
	"github.com/xuri/excelize/v2"
)

func mustRead(t *testing.T, path string, options ...excel.ReaderOptions) *excel.Reader {
	t.Helper()
	r, err := excel.NewReader(path, options...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func collect(t *testing.T, r *excel.Reader) []excel.Row {
	t.Helper()
	var rows []excel.Row
	for row, err := range r.Rows(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	return rows
}
func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
func success(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T, extension, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input."+extension)
	success(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

func TestPHPFixtures(t *testing.T) {
	for _, format := range []string{"csv", "ods"} {
		t.Run(format, func(t *testing.T) {
			r := mustRead(t, "testdata/header-and-rows."+format)
			headers, err := r.Headers(context.Background())
			success(t, err)
			equal(t, headers, []string{"email", "first_name", "last_name"})
			for range 2 {
				rows := collect(t, r)
				equal(t, len(rows), 2)
				equal(t, rows[0].Values, []any{"john@example.com", "john", "doe"})
				equal(t, rows[1].Values, []any{"mary-jane@example.com", "mary jane", "doe"})
			}
			rows := collect(t, r.Skip(1).Take(1))
			equal(t, rows[0].Values[0], "mary-jane@example.com")
			equal(t, len(collect(t, r.Take(0))), 0)
		})
	}
}

func TestHeadersAndValues(t *testing.T) {
	path := fixture(t, "csv", "title\n\n Email ,Column2,short,duplicate,duplicate,\n  JOHN@EXAMPLE.COM  , x ,tail,first,last,z,excess\nsmall\n")
	r := mustRead(t, path).HeaderOnRow(1).TrimHeaderRow().HeadersToSnakeCase().TrimValues().FormatHeadersUsing(strings.ToLower).FormatValuesUsing(func(v any, key string) any {
		if key == "email" {
			return strings.ToLower(v.(string))
		}
		return v
	})
	rows := collect(t, r)
	equal(t, rows[0].Headers, []string{"email", "column_2", "short", "duplicate", "duplicate", ""})
	equal(t, rows[0].Values, []any{"john@example.com", "x", "tail", "first", "last", "z"})
	v, ok := rows[0].Get("duplicate")
	equal(t, ok, true)
	equal(t, v, "last")
	equal(t, rows[1].Values, []any{"small", "", "", "", "", ""})
	r.UseHeaders("replacement")
	headers, err := r.Headers(context.Background())
	success(t, err)
	equal(t, headers, []string{"replacement"})
	original, err := r.OriginalHeaders(context.Background())
	success(t, err)
	equal(t, original[0], "email")
	equal(t, collect(t, r)[0].Values, []any{"JOHN@EXAMPLE.COM"})
	plain := mustRead(t, fixture(t, "csv", "***A***,zzBzz\n")).NoHeaderRow().TrimValues("*a..z").FormatValuesUsing(func(v any, key string) any { return key + ":" + v.(string) })
	equal(t, collect(t, plain)[0].Values, []any{"0:A", "1:B"})
	equal(t, collect(t, mustRead(t, path).NoHeaderRow().UseHeaders("x"))[0].Values, []any{"title"})
	for _, data := range []string{"", "header\n"} {
		equal(t, len(collect(t, mustRead(t, fixture(t, "csv", data)))), 0)
	}
}

func TestCSVEncodingEnclosuresAndBlankRows(t *testing.T) {
	path := fixture(t, "csv", "\ufeff'a';'b'\r\n'x;y';'say ''hello''\nnext'\r\n\r\n'last';''")
	r := mustRead(t, path, excel.ReaderOptions{Delimiter: ';', Enclosure: '\''})
	rows := collect(t, r)
	equal(t, len(rows), 2)
	equal(t, rows[0].Values, []any{"x;y", "say 'hello'\nnext"})
	r = mustRead(t, path, excel.ReaderOptions{Delimiter: ';', Enclosure: '\'', PreserveEmptyRows: true})
	equal(t, len(collect(t, r)), 3)
	encoded := mustRead(t, "testdata/shift-jis-encoding.csv", excel.ReaderOptions{Encoding: "SHIFT_JIS"})
	headers, err := encoded.Headers(context.Background())
	success(t, err)
	if strings.ContainsRune(strings.Join(headers, ""), '\ufffd') {
		t.Fatal("encoding was not decoded")
	}
	if len(collect(t, encoded)) == 0 {
		t.Fatal("empty Shift-JIS data")
	}
	for _, content := range []string{"h\n\"unclosed", "h\nno\"quote", "h\n\"a\"x"} {
		r := mustRead(t, fixture(t, "csv", content))
		count := 0
		for _, err := range r.Rows(context.Background()) {
			if err == nil {
				t.Fatal("expected malformed CSV error")
			}
			count++
		}
		equal(t, count, 1)
	}
}

func TestSheetSelectionAndOffset(t *testing.T) {
	for _, format := range []string{"csv", "xlsx", "ods"} {
		r := mustRead(t, "testdata/header-not-on-first-row."+format).HeaderOnRow(2).TrimHeaderRow()
		for range 2 {
			rows := collect(t, r)
			if len(rows) == 0 {
				t.Fatal("missing offset rows")
			}
			equal(t, rows[0].Headers, []string{"firstname", "lastname"})
			equal(t, rows[0].Values, []any{"Taylor", "Otwell"})
		}
	}
	r := mustRead(t, "testdata/multiple_sheets.xlsx")
	names, err := r.SheetNames()
	success(t, err)
	equal(t, names, []string{"sheet1", "sheet2"})
	equal(t, collect(t, r.FromSheet(2)), collect(t, r.FromSheetName("sheet2")))
	has, err := r.HasSheet("sheet1")
	success(t, err)
	equal(t, has, true)
	for _, invalid := range []*excel.Reader{r.FromSheet(9), mustRead(t, r.Path()).FromSheetName("absent")} {
		for _, err := range invalid.Rows(context.Background()) {
			if !errors.Is(err, excel.ErrSheetNotFound) {
				t.Fatalf("got %v", err)
			}
		}
	}
}

func TestRoundTripAndSheetHeaders(t *testing.T) {
	for _, ext := range []string{"csv", "xlsx", "ods"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "output."+ext)
			w, err := excel.NewWriter(path)
			success(t, err)
			t.Cleanup(func() { w.Close() })
			success(t, w.AddRow(excel.Row{Headers: []string{"name", "note"}, Values: []any{"Jane", " a & <tag>\n\t  end "}}))
			success(t, w.AddRow(excel.Row{Values: []any{"John", "=not a formula"}}))
			equal(t, w.NumberOfRows(), 3)
			if ext != "csv" {
				success(t, w.NameCurrentSheet("People"))
				success(t, w.AddSheet("Notes"))
				success(t, w.AddRow(excel.Row{Headers: []string{"label"}, Values: []any{"Second"}}))
				equal(t, w.NumberOfRows(), 5)
			} else {
				if w.AddSheet("Other") == nil {
					t.Fatal("CSV accepted extra sheet")
				}
			}
			success(t, w.Close())
			success(t, w.Close())
			if !errors.Is(w.AddHeader("x"), excel.ErrClosed) {
				t.Fatal("write after close")
			}
			r := mustRead(t, path)
			rows := collect(t, r)
			equal(t, len(rows), 2)
			equal(t, rows[0].Values, []any{"Jane", " a & <tag>\n\t  end "})
			equal(t, rows[1].Values, []any{"John", "=not a formula"})
			if ext != "csv" {
				equal(t, collect(t, r.FromSheet(2))[0].Values, []any{"Second"})
			}
		})
	}
}

func TestCSVStreamingAndBOM(t *testing.T) {
	for _, without := range []bool{false, true} {
		var output bytes.Buffer
		w, err := excel.NewStreamWriter("download", &output, excel.WriterOptions{Format: excel.CSV, Delimiter: ';', WithoutBOM: without})
		success(t, err)
		success(t, w.AddHeader("name", "note"))
		success(t, w.AddRows(context.Background(), slices.Values([]excel.Row{{Values: []any{"A", "x;y"}}, {Values: []any{"B", "quoted\"value"}}})))
		success(t, w.Flush())
		if output.Len() == 0 {
			t.Fatal("flush produced no output")
		}
		success(t, w.Close())
		prefix := "\ufeff"
		if without {
			prefix = ""
		}
		equal(t, output.String(), prefix+"name;note\nA;\"x;y\"\nB;\"quoted\"\"value\"\n")
		standard := csv.NewReader(strings.NewReader(strings.TrimPrefix(output.String(), "\ufeff")))
		standard.Comma = ';'
		records, err := standard.ReadAll()
		success(t, err)
		equal(t, records[2], []string{"B", "quoted\"value"})
	}
}

func TestTypedSpreadsheetValuesAndFormulas(t *testing.T) {
	for _, ext := range []string{"xlsx", "ods"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "typed."+ext)
			w, err := excel.NewWriter(path)
			success(t, err)
			defer w.Close()
			date := time.Date(2024, 9, 20, 15, 4, 5, 0, time.UTC)
			success(t, w.AddRow(excel.Row{Headers: []string{"number", "bool", "date", "formula", "text"}, Values: []any{12.75, true, date, excel.Formula("=A2*3"), "00123"}}))
			success(t, w.Close())
			r := mustRead(t, path)
			rows := collect(t, r)
			equal(t, rows[0].Values[0], 12.75)
			equal(t, rows[0].Values[1], true)
			equal(t, rows[0].Values[4], "00123")
			d, ok := rows[0].Values[2].(time.Time)
			if !ok || !d.Equal(date) {
				t.Fatalf("date %#v != %v", rows[0].Values[2], date)
			}
			formulas := collect(t, mustRead(t, path, excel.ReaderOptions{KeepFormulas: true}))
			equal(t, formulas[0].Values[3], excel.Formula("=A2*3"))
		})
	}
}

func TestXLSXStylesAndDateFormatting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "styles.xlsx")
	w, err := excel.NewWriter(path)
	success(t, err)
	defer w.Close()
	f, stream, err := w.XLSX()
	success(t, err)
	header, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 15, Color: "0000FF"}})
	success(t, err)
	style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Italic: true}, NumFmt: 14})
	success(t, err)
	success(t, stream.SetColWidth(1, 2, 25))
	w.SetHeaderStyle(header)
	success(t, w.AddRow(excel.Row{Headers: []string{"date"}, Values: []any{45555.0}}, style))
	code := `[White]0.00 "months"`
	numeric, err := f.NewStyle(&excelize.Style{CustomNumFmt: &code})
	success(t, err)
	success(t, w.AddRow(excel.Row{Values: []any{12.75}}, numeric))
	elapsed, err := f.NewStyle(&excelize.Style{NumFmt: 46})
	success(t, err)
	success(t, w.AddRow(excel.Row{Values: []any{1.5}}, elapsed))
	success(t, w.Close())
	native, err := excelize.OpenFile(path)
	success(t, err)
	defer native.Close()
	id, err := native.GetCellStyle("Sheet1", "A1")
	success(t, err)
	equal(t, id, header)
	id, err = native.GetCellStyle("Sheet1", "A2")
	success(t, err)
	equal(t, id, style)
	r := mustRead(t, path, excel.ReaderOptions{PreserveDateTimeFormatting: true})
	equal(t, collect(t, r)[0].Values[0], "09-20-24")
	typed := collect(t, mustRead(t, path))
	equal(t, typed[1].Values[0], 12.75)
	equal(t, typed[2].Values[0], 36*time.Hour)
	rows := collect(t, mustRead(t, "testdata/formatted_dates.xlsx"))
	if _, ok := rows[0].Values[1].(time.Time); !ok {
		t.Fatalf("date %#v", rows[0])
	}
}

func TestSparseXLSXFormulasAndEmptyRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sparse.xlsx")
	f := excelize.NewFile()
	defer f.Close()
	success(t, f.SetCellValue("Sheet1", "A1", "heading"))
	success(t, f.SetCellFormula("Sheet1", "C3", "1+2"))
	success(t, f.SaveAs(path))
	r := mustRead(t, path, excel.ReaderOptions{KeepFormulas: true, PreserveEmptyRows: true}).NoHeaderRow()
	rows := collect(t, r)
	equal(t, len(rows), 3)
	equal(t, rows[2].Values, []any{"", "", excel.Formula("=1+2")})
	for _, ext := range []string{"csv", "xlsx"} {
		for _, preserve := range []bool{false, true} {
			r := mustRead(t, "testdata/empty_rows."+ext, excel.ReaderOptions{PreserveEmptyRows: preserve})
			want := 2
			if preserve {
				want = 3
			}
			equal(t, len(collect(t, r)), want)
		}
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestErrorsAndCancellation(t *testing.T) {
	_, err := excel.NewReader("a.xls")
	if !errors.Is(err, excel.ErrUnsupportedFormat) {
		t.Fatal(err)
	}
	_, err = excel.NewReader("a.csv", excel.ReaderOptions{Delimiter: '"'})
	if err == nil {
		t.Fatal("accepted same enclosure and delimiter")
	}
	r := mustRead(t, fixture(t, "csv", "h\na\nb\n"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	count := 0
	for _, err := range r.Rows(ctx) {
		if count == 0 {
			success(t, err)
			cancel()
		} else if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		count++
	}
	equal(t, count, 2)
	for _, ext := range []string{"csv", "xlsx", "ods"} {
		w, err := excel.NewStreamWriter("bad."+ext, failingSink{})
		success(t, err)
		success(t, w.AddHeader("name"))
		if err := w.Close(); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("%s: %v", ext, err)
		}
		if err := w.Close(); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("lost finalization error")
		}
	}
	for _, path := range []string{"testdata/missing.csv", fixture(t, "ods", "not a zip"), fixture(t, "xlsx", "not a zip")} {
		count := 0
		for _, err := range mustRead(t, path).Rows(context.Background()) {
			if err == nil {
				t.Fatal("expected error")
			}
			count++
		}
		equal(t, count, 1)
	}
}

type customBook struct{}

func (customBook) SheetNames() ([]string, error) { return []string{"Custom"}, nil }
func (customBook) Close() error                  { return nil }
func (customBook) Rows(context.Context, string) iter.Seq2[[]any, error] {
	return func(yield func([]any, error) bool) {
		values := make([]any, 1)
		for _, value := range []string{"name", "replacement", "second"} {
			values[0] = value
			if !yield(values, nil) {
				return
			}
		}
	}
}

type customOutput struct{ io.Writer }

func (w customOutput) WriteRow(v []any, style any) error {
	_, err := fmt.Fprintf(w.Writer, "%v:%v\n", style, v)
	return err
}
func (customOutput) AddSheet(string) error    { return nil }
func (customOutput) RenameSheet(string) error { return nil }
func (customOutput) Flush() error             { return nil }
func (customOutput) Close() error             { return nil }

func TestReplaceableEngines(t *testing.T) {
	r := mustRead(t, "virtual.csv", excel.ReaderOptions{Open: func(string, excel.ReaderOptions) (excel.ReadBackend, error) { return customBook{}, nil }})
	equal(t, collect(t, r)[0].Values, []any{"replacement"})
	rows := collect(t, r.NoHeaderRow())
	for i, want := range []string{"name", "replacement", "second"} {
		equal(t, rows[i].Values, []any{want})
	}
	var output bytes.Buffer
	w, err := excel.NewStreamWriter("virtual.ods", &output, excel.WriterOptions{HeaderStyle: "bold", Backend: func(out io.Writer) (excel.WriteBackend, error) { return customOutput{out}, nil }})
	success(t, err)
	success(t, w.AddRow(excel.Row{Headers: []string{"name"}, Values: []any{"replacement"}}, "custom"))
	success(t, w.Close())
	equal(t, output.String(), "bold:[name]\ncustom:[replacement]\n")
}

func TestODSNativeStylesAndDurations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "styled.ods")
	w, err := excel.NewWriter(path, excel.WriterOptions{ODSStyles: `<style:style style:name="heading" style:family="table-cell"><style:text-properties fo:font-weight="bold"/></style:style>`, HeaderStyle: "heading"})
	success(t, err)
	defer w.Close()
	durations := []time.Duration{-25*time.Hour - 5*time.Nanosecond, 1<<63 - 1, -1 << 63}
	for _, d := range durations {
		success(t, w.AddRow(excel.Row{Headers: []string{"elapsed"}, Values: []any{d}}))
	}
	success(t, w.Close())
	rows := collect(t, mustRead(t, path))
	for i, d := range durations {
		equal(t, rows[i].Values[0], d)
	}
	z, err := zip.OpenReader(path)
	success(t, err)
	defer z.Close()
	for _, f := range z.File {
		if f.Name == "styles.xml" {
			in, err := f.Open()
			success(t, err)
			data, err := io.ReadAll(in)
			in.Close()
			success(t, err)
			if !bytes.Contains(data, []byte(`fo:font-weight="bold"`)) {
				t.Fatal("missing native style")
			}
		}
	}
}

func Example() {
	var output bytes.Buffer
	w, err := excel.NewStreamWriter("people.csv", &output, excel.WriterOptions{WithoutBOM: true})
	if err != nil {
		panic(err)
	}
	if err := w.AddRow(excel.Row{Headers: []string{"first_name", "last_name"}, Values: []any{"Jane", "Doe"}}); err != nil {
		panic(err)
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	fmt.Print(output.String())
	// Output:
	// first_name,last_name
	// Jane,Doe
}
