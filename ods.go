package simpleexcel

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

const odsMIME = "application/vnd.oasis.opendocument.spreadsheet"
const odsNamespaces = ` xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:of="urn:oasis:names:tc:opendocument:xmlns:of:1.2" office:version="1.2"`
const tableNS = "urn:oasis:names:tc:opendocument:xmlns:table:1.0"

type odsBook struct {
	archive *zip.ReadCloser
	content *zip.File
	options ReaderOptions
}

func openODS(path string, options ReaderOptions) (ReadBackend, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	for _, f := range z.File {
		if f.Name == "content.xml" {
			return &odsBook{z, f, options}, nil
		}
	}
	z.Close()
	return nil, errors.New("ODS has no content.xml")
}
func (b *odsBook) Close() error { return b.archive.Close() }
func (b *odsBook) SheetNames() ([]string, error) {
	f, err := b.content.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d := xml.NewDecoder(f)
	var names []string
	for {
		t, err := d.Token()
		if err == io.EOF {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
		if s, ok := t.(xml.StartElement); ok && s.Name.Space == tableNS && s.Name.Local == "table" {
			names = append(names, attr(s.Attr, "name"))
		}
	}
}
func attr(attrs []xml.Attr, name string) string {
	for _, a := range attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}
func repeat(attrs []xml.Attr, name string, max int) (int, error) {
	s := attr(attrs, name)
	if s == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("invalid ODS %s: %q", name, s)
	}
	return n, nil
}

func odsText(d *xml.Decoder) (string, error) {
	var text strings.Builder
	depth, paragraphs, paragraphDepth := 1, 0, 0
	for depth > 0 {
		t, err := d.Token()
		if err != nil {
			return "", err
		}
		switch v := t.(type) {
		case xml.StartElement:
			depth++
			switch v.Name.Local {
			case "p":
				if paragraphs > 0 {
					text.WriteByte('\n')
				}
				paragraphs++
				paragraphDepth = depth
			case "s":
				n, err := repeat(v.Attr, "c", 1<<20)
				if err != nil {
					return "", err
				}
				text.WriteString(strings.Repeat(" ", n))
			case "tab":
				text.WriteByte('\t')
			case "line-break":
				text.WriteByte('\n')
			}
		case xml.EndElement:
			if depth == paragraphDepth {
				paragraphDepth = 0
			}
			depth--
		case xml.CharData:
			if paragraphDepth > 0 {
				text.Write(v)
			}
		}
	}
	return text.String(), nil
}

func odsValue(attrs []xml.Attr, text string, formulas bool) (any, error) {
	if f := attr(attrs, "formula"); formulas && f != "" {
		if i := strings.Index(f, ":="); i >= 0 {
			f = f[i+1:]
		}
		return Formula(f), nil
	}
	switch attr(attrs, "value-type") {
	case "float", "currency", "percentage":
		return strconv.ParseFloat(attr(attrs, "value"), 64)
	case "boolean":
		return strconv.ParseBool(attr(attrs, "boolean-value"))
	case "date":
		s := attr(attrs, "date-value")
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t, nil
			}
		}
		return nil, fmt.Errorf("invalid ODS date %q", s)
	case "time":
		return parseODSDuration(attr(attrs, "time-value"))
	case "string":
		if v := attr(attrs, "string-value"); v != "" {
			return v, nil
		}
	}
	return text, nil
}

func parseODSDuration(s string) (time.Duration, error) {
	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	if !strings.HasPrefix(s, "PT") {
		return 0, fmt.Errorf("unsupported ODS duration %q", s)
	}
	s = strings.NewReplacer("H", "h", "M", "m", "S", "s").Replace(strings.TrimPrefix(s, "PT"))
	if negative {
		s = "-" + s
	}
	return time.ParseDuration(s)
}

func (b *odsBook) readRow(d *xml.Decoder, start xml.StartElement) ([]any, error) {
	var values []any
	for {
		t, err := d.Token()
		if err != nil {
			return nil, err
		}
		switch v := t.(type) {
		case xml.StartElement:
			if v.Name.Local != "table-cell" && v.Name.Local != "covered-table-cell" {
				continue
			}
			n, err := repeat(v.Attr, "number-columns-repeated", 16384)
			if err != nil {
				return nil, err
			}
			if len(values)+n > 16384 {
				return nil, errors.New("ODS row exceeds 16384 columns")
			}
			text, err := odsText(d)
			if err != nil {
				return nil, err
			}
			value, err := odsValue(v.Attr, text, b.options.KeepFormulas)
			if err != nil {
				return nil, err
			}
			for range n {
				values = append(values, value)
			}
		case xml.EndElement:
			if v.Name == start.Name {
				for len(values) > 0 && values[len(values)-1] == "" {
					values = values[:len(values)-1]
				}
				return values, nil
			}
		}
	}
}

func (b *odsBook) Rows(ctx context.Context, sheet string) iter.Seq2[[]any, error] {
	return func(yield func([]any, error) bool) {
		f, err := b.content.Open()
		if err != nil {
			yield(nil, err)
			return
		}
		defer f.Close()
		d := xml.NewDecoder(f)
		active := false
		count := 0
		for {
			if err := ctx.Err(); err != nil {
				yield(nil, err)
				return
			}
			t, err := d.Token()
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			switch s := t.(type) {
			case xml.StartElement:
				if s.Name.Space != tableNS {
					continue
				}
				if s.Name.Local == "table" {
					active = attr(s.Attr, "name") == sheet
					if !active {
						if err := d.Skip(); err != nil {
							yield(nil, err)
							return
						}
					}
					continue
				}
				if !active || s.Name.Local != "table-row" {
					continue
				}
				n, err := repeat(s.Attr, "number-rows-repeated", 1048576)
				if err != nil {
					yield(nil, err)
					return
				}
				values, err := b.readRow(d, s)
				if err != nil {
					yield(nil, err)
					return
				}
				count += n
				if count > 1048576 {
					yield(nil, errors.New("ODS sheet exceeds 1048576 rows"))
					return
				}
				if !b.options.PreserveEmptyRows && emptyRow(values) {
					continue
				}
				for range n {
					if err := ctx.Err(); err != nil {
						yield(nil, err)
						return
					}
					if !yield(append([]any(nil), values...), nil) {
						return
					}
				}
			case xml.EndElement:
				if active && s.Name.Space == tableNS && s.Name.Local == "table" {
					return
				}
			}
		}
	}
}

type odsSheet struct {
	name   string
	file   *os.File
	buffer *bufio.Writer
}
type odsOutput struct {
	out    io.Writer
	sheets []*odsSheet
	styles string
}

func newODS(out io.Writer, styles string) (*odsOutput, error) {
	w := &odsOutput{out: out, styles: styles}
	if err := w.AddSheet("Sheet1"); err != nil {
		return nil, err
	}
	return w, nil
}
func (w *odsOutput) AddSheet(name string) error {
	if name == "" {
		name = fmt.Sprintf("Sheet%d", len(w.sheets)+1)
	}
	if err := w.validName(name, -1); err != nil {
		return err
	}
	f, err := os.CreateTemp("", "simple-excel-*.xml")
	if err != nil {
		return err
	}
	w.sheets = append(w.sheets, &odsSheet{name, f, bufio.NewWriter(f)})
	return nil
}
func (w *odsOutput) validName(name string, current int) error {
	if name == "" || strings.ContainsAny(name, "[]:*?/\\") {
		return fmt.Errorf("invalid sheet name %q", name)
	}
	for i, s := range w.sheets {
		if i != current && s.name == name {
			return fmt.Errorf("duplicate sheet %q", name)
		}
	}
	return nil
}
func (w *odsOutput) RenameSheet(name string) error {
	if err := w.validName(name, len(w.sheets)-1); err != nil {
		return err
	}
	w.sheets[len(w.sheets)-1].name = name
	return nil
}
func escapeXML(s string) string { var b bytes.Buffer; xml.EscapeText(&b, []byte(s)); return b.String() }
func odsParagraph(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case ' ':
			b.WriteString("<text:s/>")
		case '\n':
			b.WriteString("<text:line-break/>")
		case '\t':
			b.WriteString("<text:tab/>")
		default:
			b.WriteString(escapeXML(string(c)))
		}
	}
	return "<text:p>" + b.String() + "</text:p>"
}
func (w *odsOutput) WriteRow(values []any, style any) error {
	styleName := ""
	if style != nil {
		var ok bool
		styleName, ok = style.(string)
		if !ok {
			return errors.New("ODS style must be a native style name")
		}
	}
	var row strings.Builder
	row.WriteString("<table:table-row>")
	for _, value := range values {
		attributes, text := "", ""
		switch v := value.(type) {
		case nil:
		case string:
			attributes = ` office:value-type="string"`
			text = v
		case Formula:
			attributes = ` office:value-type="float" office:value="0" table:formula="of:=` + escapeXML(strings.TrimPrefix(string(v), "=")) + `"`
		case bool:
			attributes = fmt.Sprintf(` office:value-type="boolean" office:boolean-value="%t"`, v)
		case time.Time:
			attributes = ` office:value-type="date" office:date-value="` + v.Format(time.RFC3339Nano) + `"`
		case time.Duration:
			sign := ""
			nanos := uint64(v)
			if v < 0 {
				sign = "-"
				nanos = uint64(-(v + 1)) + 1
			}
			seconds := strconv.FormatUint(nanos/uint64(time.Second), 10)
			if fraction := nanos % uint64(time.Second); fraction != 0 {
				seconds += "." + strings.TrimRight(fmt.Sprintf("%09d", fraction), "0")
			}
			attributes = ` office:value-type="time" office:time-value="` + sign + "PT" + seconds + `S"`
		default:
			n, err := strconv.ParseFloat(fmt.Sprint(v), 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
				return fmt.Errorf("unsupported ODS value %T", value)
			}
			attributes = ` office:value-type="float" office:value="` + strconv.FormatFloat(n, 'g', -1, 64) + `"`
		}
		if styleName != "" {
			attributes += ` table:style-name="` + escapeXML(styleName) + `"`
		}
		row.WriteString("<table:table-cell" + attributes + ">" + odsParagraph(text) + "</table:table-cell>")
	}
	row.WriteString("</table:table-row>")
	_, err := w.sheets[len(w.sheets)-1].buffer.WriteString(row.String())
	return err
}
func (w *odsOutput) Flush() error { return w.sheets[len(w.sheets)-1].buffer.Flush() }
func (w *odsOutput) Close() (result error) {
	defer func() {
		for _, s := range w.sheets {
			result = errors.Join(result, s.file.Close(), os.Remove(s.file.Name()))
		}
	}()
	z := zip.NewWriter(w.out)
	defer func() { result = errors.Join(result, z.Close()) }()
	mime, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(mime, odsMIME); err != nil {
		return err
	}
	content, err := z.Create("content.xml")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(content, xml.Header+"<office:document-content"+odsNamespaces+"><office:body><office:spreadsheet>"); err != nil {
		return err
	}
	for _, s := range w.sheets {
		if err := s.buffer.Flush(); err != nil {
			return err
		}
		if _, err := s.file.Seek(0, 0); err != nil {
			return err
		}
		if _, err := io.WriteString(content, `<table:table table:name="`+escapeXML(s.name)+`">`); err != nil {
			return err
		}
		if _, err := io.Copy(content, s.file); err != nil {
			return err
		}
		if _, err := io.WriteString(content, "</table:table>"); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(content, "</office:spreadsheet></office:body></office:document-content>"); err != nil {
		return err
	}
	styles, err := z.Create("styles.xml")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(styles, xml.Header+"<office:document-styles"+odsNamespaces+"><office:styles>"+w.styles+"</office:styles></office:document-styles>"); err != nil {
		return err
	}
	manifest, err := z.Create("META-INF/manifest.xml")
	if err != nil {
		return err
	}
	_, err = io.WriteString(manifest, xml.Header+`<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.2"><manifest:file-entry manifest:full-path="/" manifest:media-type="`+odsMIME+`" manifest:version="1.2"/><manifest:file-entry manifest:full-path="content.xml" manifest:media-type="text/xml"/><manifest:file-entry manifest:full-path="styles.xml" manifest:media-type="text/xml"/></manifest:manifest>`)
	return err
}
