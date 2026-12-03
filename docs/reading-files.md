---
title: Reading files
weight: 4
---

## Reading a CSV

Imagine you have a CSV with this content.

```csv
email,first_name
john@example.com,john
jane@example.com,jane
```

```go
func readCSV(ctx context.Context, pathToCSV string) error {
    reader, err := simpleexcel.NewReader(pathToCSV)
    if err != nil {
        return err
    }
    for row, err := range reader.Rows(ctx) {
        if err != nil {
            return err
        }
        email, _ := row.Get("email")
        fmt.Println(email)
    }
    return nil
}
```

Import `context`, `fmt` and `github.com/spatie/simple-excel-go`. Use `row.Get("email")` for a named column or `row.Values[0]` for a positional column. CSV values are strings.

### Reading an Excel file

Reading an Excel file is identical to reading a CSV file. Just make sure that the path given to `NewReader` ends with `xlsx`. ODS files use the same interface with an `ods` extension.

When a path has no extension, set `ReaderOptions.Format` to `simpleexcel.XLSX`.

### Working with iterators

`Rows` reads until you stop iteration or an error occurs. Always handle the error, even if you only want a subset of rows.

Here's a quick, silly example where we only want to process rows that have a `first_name` containing more than five characters:

```go
func printLongNames(ctx context.Context, reader *simpleexcel.Reader) error {
    for row, err := range reader.Rows(ctx) {
        if err != nil {
            return err
        }
        value, _ := row.Get("first_name")
        if name, ok := value.(string); ok && len(name) > 5 {
            fmt.Println(name)
        }
    }
    return nil
}
```

Stop iteration with `break` to close the file early. CSV and ODS read records incrementally. XLSX reads retain worksheet data and shared strings in memory.

### Reading a file without headers

If the file does not contain a header row, use `NoHeaderRow`:

```go
func readWithoutHeaders(ctx context.Context, reader *simpleexcel.Reader) error {
    reader.NoHeaderRow()
    for row, err := range reader.Rows(ctx) {
        if err != nil {
            return err
        }
        fmt.Println(row.Values)
    }
    return nil
}
```

Rows then have a nil `Headers` slice and positional `Values`.

### Manually setting the headers

If you would like to use a specific list of headers, use `UseHeaders`:

```go
func customHeaders(ctx context.Context, reader *simpleexcel.Reader) ([]string, error) {
    reader.UseHeaders("email_address", "given_name")
    return reader.Headers(ctx)
}
```

If your file already contains a header row, it will be ignored and replaced with your custom headers. If it does not contain a header row, also use `NoHeaderRow()`.

### Working with multiple sheet documents

Excel files can include multiple spreadsheets. Select the sheet by a one-based index or its exact name.

Use `reader.FromSheet(3)` to select by index or `reader.FromSheetName("Posts")` to select by name. You can retrieve all sheet names with `SheetNames()` or check whether one exists with `HasSheet("Posts")`. Both return an error alongside their result.

### Retrieving header row values

Use `Headers(ctx)` to retrieve headers. If you used `UseHeaders`, these are returned instead of the actual file headers. `OriginalHeaders(ctx)` returns the file's headers after trimming and formatting, before custom replacement.

```go
func readHeaders(ctx context.Context, reader *simpleexcel.Reader) ([]string, error) {
    return reader.Headers(ctx)
}
```

### Dealing with headers that are not on the first line

Use `HeaderOnRow()` to indicate where the headers are present. Any data above that row is discarded. The index starts at zero. Blank rows do not count unless `PreserveEmptyRows` is enabled.

For example, `reader.HeaderOnRow(2).TrimHeaderRow()` skips two nonempty rows above the header.

### Trimming headers

If the file contains a title row with extra whitespace, use `TrimHeaderRow()`. Pass a character set, such as `TrimHeaderRow(" *")`, to choose which characters to trim. Ranges such as `a..z` are supported.

### Convert headers to snake_case

Use `HeadersToSnakeCase()` to convert headers such as `First Name`, `jobTitle` and `Column2` into `first_name`, `job_title` and `column_2`.

### Manually formatting headers

Use `FormatHeadersUsing()` with a function. Formatting runs after trimming and snake_case conversion.

```go
func readFormattedHeaders(ctx context.Context, reader *simpleexcel.Reader) ([]string, error) {
    reader.FormatHeadersUsing(func(header string) string {
        return header + "_simple_excel"
    })
    return reader.Headers(ctx)
}
```

### Trimming and formatting values

Just like you can clean up header names, you can clean up data values themselves. `TrimValues()` strips whitespace from string values. `TrimValues("*")` strips a character set from both ends, not a suffix. Non-string values, such as dates, are untouched.

For full control, use `FormatValuesUsing()`. The function receives the value and its header key. Without headers, the key is the decimal column index.

```go
func printNormalizedEmails(ctx context.Context, reader *simpleexcel.Reader) error {
    reader.TrimValues().FormatValuesUsing(func(value any, key string) any {
        if key == "email" {
            if text, ok := value.(string); ok {
                return strings.ToLower(text)
            }
        }
        return value
    })
    for row, err := range reader.Rows(ctx) {
        if err != nil {
            return err
        }
        email, _ := row.Get("email")
        fmt.Println(email)
    }
    return nil
}
```

Import `strings` for this example.

### Manually working with the reader object

Use `ReaderOptions.ConfigureXLSX` to configure the native `*excelize.File` each time an XLSX file opens. The callback runs before sheet selection and row reading. Do not close the file yourself.

For a different engine, supply `ReaderOptions.Open` with a function returning your implementation of `ReadBackend`.

### Limiting the result set

`Take` limits the number of data rows. `Skip` defines where to start after the header.

For example, `reader.Skip(10).Take(5)` returns data rows 11 through 15.

### Reading cells that contain formulas

Normally, cells containing formulas return the cached computed value stored in the file. This package does not evaluate formulas. Set `ReaderOptions.KeepFormulas` to return the formula instead.

### Preserve date formatting

By default spreadsheet dates are returned as `time.Time` and elapsed times as `time.Duration`. Set `ReaderOptions.PreserveDateTimeFormatting` to return formatted XLSX date strings instead. Formatting follows Excelize's number-format rules. This option does not format ODS dates.

### Preserve empty rows

Set `ReaderOptions.PreserveEmptyRows` to include empty rows.

### Using an alternative delimiter, enclosure or encoding

CSV defaults to a comma delimiter, double quote enclosure and UTF-8 encoding. Use options to change them:

```go
func openCSV(pathToCSV string) (*simpleexcel.Reader, error) {
    return simpleexcel.NewReader(pathToCSV, simpleexcel.ReaderOptions{
        Delimiter: ';',
        Enclosure: '\'',
        Encoding:  "SHIFT_JIS",
    })
}
```
