---
title: Writing files
weight: 5
---

## Writing files

Here's how you can write a CSV file:

```go
func writeCSV(pathToCSV string) error {
    writer, err := simpleexcel.NewWriter(pathToCSV)
    if err != nil {
        return err
    }
    defer writer.Close()

    if err := writer.AddRow(simpleexcel.Row{
        Headers: []string{"first_name", "last_name"},
        Values:  []any{"John", "Doe"},
    }); err != nil {
        return err
    }
    if err := writer.AddRow(simpleexcel.Row{Values: []any{"Jane", "Doe"}}); err != nil {
        return err
    }
    return writer.Close()
}
```

The file contains:

```csv
first_name,last_name
John,Doe
Jane,Doe
```

Import `github.com/spatie/simple-excel-go`. `Row` uses slices to preserve column order. The first keyed row supplies automatic headers. Later rows use the supplied value order.

### Manually set the header from array

Instead of automatically detecting a header row, set it manually:

```go
func writePerson(writer *simpleexcel.Writer) error {
    if err := writer.AddHeader("first_name", "last_name"); err != nil {
        return err
    }
    return writer.AddRow(simpleexcel.Row{Values: []any{"John", "Doe"}})
}
```

An unkeyed row does not generate an automatic header.

### Writing an Excel file

Writing an Excel file is identical to writing CSV. Just make sure that the path given to `NewWriter` ends with `xlsx`. ODS uses an `ods` extension. `WriterOptions.Format` overrides extension detection.

Always call `Close()` before accessing the output file and to receive finalization errors. Go garbage collection does not close the writer. A deferred close cleans up on early returns, but an explicit final close is still needed to check the result. Spreadsheet exports use temporary disk storage while writing.

### Streaming an Excel file to the browser

Instead of writing a named file, provide an `io.Writer`, such as an HTTP response:

```go
func downloadPeople(response http.ResponseWriter) error {
    response.Header().Set("Content-Type", "text/csv")
    response.Header().Set("Content-Disposition", `attachment; filename="people.csv"`)
    writer, err := simpleexcel.NewStreamWriter("people.csv", response)
    if err != nil {
        return err
    }
    defer writer.Close()

    if err := writer.AddRow(simpleexcel.Row{
        Headers: []string{"first_name", "last_name"},
        Values:  []any{"Jane", "Doe"},
    }); err != nil {
        return err
    }
    return writer.Close()
}
```

Import `net/http` for this example. The caller supplies HTTP headers. Use the XLSX content type `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` or ODS content type `application/vnd.oasis.opendocument.spreadsheet` for those formats.

Call `Flush()` periodically for large CSV streams, then flush the HTTP response if supported. XLSX and ODS archives are only sent at `Close()`.

### Writing multiple rows at once

Use `AddRows` with an `iter.Seq[Row]` to consume rows incrementally. A slice can be passed through `slices.Values`:

```go
func writePeople(ctx context.Context, writer *simpleexcel.Writer) error {
    return writer.AddRows(ctx, slices.Values([]simpleexcel.Row{
        {Headers: []string{"name"}, Values: []any{"John"}},
        {Values: []any{"Jane"}},
    }))
}
```

Import `context` and `slices` for this example.

### Writing a file without titles

Use `NoHeaderRow()` if a title row should not be added automatically:

```go
func writeWithoutHeader(writer *simpleexcel.Writer) error {
    writer.NoHeaderRow()
    return writer.AddRow(simpleexcel.Row{
        Headers: []string{"first_name", "last_name"},
        Values:  []any{"Jane", "Doe"},
    })
}
```

This outputs only `Jane,Doe`.

### Adding layout

Use the native XLSX workbook to create styles, then pass the resulting style ID to `AddRow`. `SetHeaderStyle` applies to both automatic and explicit headers:

```go
func styleHeader(writer *simpleexcel.Writer) error {
    workbook, _, err := writer.XLSX()
    if err != nil {
        return err
    }
    styleID, err := workbook.NewStyle(&excelize.Style{
        Font: &excelize.Font{Bold: true, Size: 15, Color: "0000FF"},
        Alignment: &excelize.Alignment{WrapText: true},
        Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFFF00"}},
    })
    if err != nil {
        return err
    }
    writer.SetHeaderStyle(styleID)
    return nil
}
```

Import `github.com/xuri/excelize/v2` for layout types. You can also pass the style ID to `AddRow` to style a data row. For more information, see the [Excelize style documentation](https://xuri.me/excelize/en/style.html).

ODS styles use OpenDocument XML in `WriterOptions.ODSStyles` and a style name for `SetHeaderStyle` or `AddRow`. CSV ignores styles.

### Setting column widths and row heights

Access the underlying XLSX stream to set column widths before adding rows:

```go
func setColumnWidths(writer *simpleexcel.Writer) error {
    _, stream, err := writer.XLSX()
    if err != nil {
        return err
    }
    return stream.SetColWidth(1, 8, 25)
}
```

Excelize coordinates start at one. Row heights and per-cell styles are available through Excelize's `RowOpts` and `Cell` types when using the stream directly. Do not mix normal workbook cell writes with stream writes on a sheet.

### Creating additional sheets

By default the writer writes to the first sheet. Use `NameCurrentSheet` to rename it, and `AddSheet` for another sheet:

```go
func addCommentsSheet(writer *simpleexcel.Writer) error {
    if err := writer.NameCurrentSheet("Posts"); err != nil {
        return err
    }
    return writer.AddSheet("Comments")
}
```

Pass an empty name to create names such as `Sheet2`. Each sheet starts with automatic header detection unless `NoHeaderRow` was set globally. CSV does not support sheet naming or additional sheets.

### Using an alternative delimiter

Configure the CSV delimiter and enclosure at creation:

```go
func createCSV(pathToCSV string) (*simpleexcel.Writer, error) {
    return simpleexcel.NewWriter(pathToCSV, simpleexcel.WriterOptions{
        Delimiter: ';',
    })
}
```

### Getting the number of rows written

`NumberOfRows()` includes the automatically added header row. One keyed row with an automatic header counts as two rows. Writes made directly through the native engine are not counted.

### Disable BOM

Set `WriterOptions.WithoutBOM` to disable adding a BOM to the start of a CSV file. This must be configured at creation.

### Manually working with the writer object

`XLSX()` returns the workbook and current stream. Layout settings apply to that stream. After adding a sheet, request the handles again to obtain the new current stream.

For a different engine, supply `WriterOptions.Backend` with a function returning your implementation of `WriteBackend`.
