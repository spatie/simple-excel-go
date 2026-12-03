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
```

`ctx` is a `context.Context`. `Rows` returns an `iter.Seq2[Row, error]`. Each row has ordered `Headers` and `Values` slices. Use `row.Get("email")` for a named column or `row.Values[0]` for a positional column. `Get` returns `(nil, false)` for missing headers. Duplicate headers remain in the slices, and `Get` selects the last duplicate.

With headers, short rows are padded with empty strings and extra values are discarded. CSV values remain strings, including identifiers such as `00123`.

### Reading an Excel file

Reading an Excel file is identical to reading a CSV file. Just make sure that the path given to `NewReader` ends with `xlsx`. ODS files use the same interface with an `ods` extension.

When a path has no extension, specify the format:

```go
reader, err := simpleexcel.NewReader("uploaded-file", simpleexcel.ReaderOptions{
    Format: simpleexcel.XLSX,
})
```

`NewReader` validates the format and CSV separators. Opening the file is deferred until rows or metadata are requested. A missing or corrupt file produces an error then.

### Working with iterators

`Rows` reads until you stop iteration or an error occurs. Always handle the error, even if you only want a subset of rows.

Here's a quick, silly example where we only want to process rows that have a `first_name` containing more than five characters:

```go
for row, err := range reader.Rows(ctx) {
    if err != nil {
        return err
    }
    value, _ := row.Get("first_name")
    if name, ok := value.(string); ok && len(name) > 5 {
        fmt.Println(name)
    }
}
```

Each `Rows` call opens an independent iterator with the same skip and take settings. You can read a file again after requesting headers or breaking a previous iteration. `break` releases the file immediately. The reader itself needs no `Close` method. Do not mutate its settings while an iterator is running. Cancellation is checked between rows, not during a blocking filesystem operation or archive opening.

CSV and ODS reads use memory proportional to the current record and metadata. ODS sheet discovery scans `content.xml` before reading the selected sheet. Typed XLSX reads use Excelize cell and style access, which retains worksheet data and shared strings in memory. An iterator avoids a second result collection but does not make XLSX reads constant-memory.

### Reading a file without headers

If the file does not contain a header row, use `NoHeaderRow()`:

```go
reader.NoHeaderRow()
```

Rows then have a nil `Headers` slice and positional `Values`. Header offsets have no effect in this mode.

### Manually setting the headers

If you would like to use a specific list of headers, use `UseHeaders()`:

```go
reader.UseHeaders("email_address", "given_name")
```

If your file already contains a header row, it will be ignored and replaced with your custom headers. If it does not contain a header row, also use `NoHeaderRow()`.

### Working with multiple sheet documents

Excel files can include multiple spreadsheets. Select the sheet by a one-based index or its exact name:

```go
reader.FromSheet(3)
reader.FromSheetName("Posts")

names, err := reader.SheetNames()
hasPosts, err := reader.HasSheet("Posts")
```

The last selection method wins. An absent sheet returns an error matching `ErrSheetNotFound`. CSV has one sheet named `Sheet1`.

### Retrieving header row values

Use `Headers(ctx)` to retrieve headers. If you used `UseHeaders`, these are returned instead of the actual file headers. `OriginalHeaders(ctx)` returns the file's headers after trimming and formatting, before custom replacement.

```go
headers, err := reader.Headers(ctx)
originalHeaders, err := reader.OriginalHeaders(ctx)
```

An empty file has nil original headers. `NoHeaderRow()` also makes original headers nil.

### Dealing with headers that are not on the first line

Use `HeaderOnRow()` to indicate where the headers are present. Any data above that row is discarded. The index starts at zero. Blank rows do not count unless `PreserveEmptyRows` is enabled.

```go
reader.HeaderOnRow(2).TrimHeaderRow()
```

This skips two nonempty rows above the header.

### Trimming headers

Use `TrimHeaderRow()` to remove space, tab, newline, carriage return, NUL and vertical tab from both ends of headers. Pass a character set to trim other characters. ASCII ranges such as `a..z` are supported. Unicode characters are treated as characters rather than UTF-8 bytes.

```go
reader.TrimHeaderRow(" *")
```

### Convert headers to snake_case

Use `HeadersToSnakeCase()` to convert headers such as `First Name`, `jobTitle` and `Column2` into `first_name`, `job_title` and `column_2`.

### Manually formatting headers

Use `FormatHeadersUsing()` with a function. Formatting runs after trimming and snake_case conversion.

```go
reader.FormatHeadersUsing(func(header string) string {
    return header + "_simple_excel"
})
```

### Trimming and formatting values

Just like you can clean up header names, you can clean up data values themselves. `TrimValues()` strips whitespace from string values. `TrimValues("*")` strips a character set from both ends, not a suffix. Non-string values, such as dates, are untouched.

For full control, use `FormatValuesUsing()`. The function receives the value and its header key. Without headers, the key is the decimal column index.

```go
reader.TrimValues().FormatValuesUsing(func(value any, key string) any {
    if key == "email" {
        if text, ok := value.(string); ok {
            return strings.ToLower(text)
        }
    }
    return value
})
```

### Manually working with the reader object

Use `ReaderOptions.ConfigureXLSX` to configure the native `*excelize.File` each time an XLSX file opens. The callback runs before sheet selection and row reading. Do not close the file yourself.

For a different engine, supply `ReaderOptions.Open`. It returns your implementation of `ReadBackend`. Header handling, trimming, skip and take still apply to the replacement's output. Each iterator owns its backend and closes it on completion or early break. Read-side close errors are ignored during row iteration, as with ordinary read-only files.

The backend may reuse each slice yielded by `Rows` after the yield callback returns. The reader copies that slice before formatting or yielding it, including without headers, so retaining one row does not let later reads overwrite its values. This is a shallow copy. A backend returning mutable values such as maps or byte slices must give them an appropriate lifetime.

### Limiting the result set

`Take` limits the number of data rows. `Skip` defines where to start after the header:

```go
reader.Skip(10).Take(5)
```

This returns data rows 11 through 15. Both settings are reapplied on every iteration. `Take(0)` returns no rows. Negative header offsets, skip counts and limits return errors when the file is opened.

### Reading cells that contain formulas

Normally, cells containing formulas return the cached computed value stored in the file. This package does not evaluate formulas. Files without cached results may return an empty value or the engine's stored default.

Set `ReaderOptions.KeepFormulas` to return a `Formula` string beginning with `=`. The ODS namespace prefix is removed. Spreadsheet errors such as `#DIV/0!` remain strings.

### Preserve date formatting

By default spreadsheet dates are returned as `time.Time`. Excel dates have no timezone, and are represented in UTC without timezone conversion. Elapsed XLSX formats such as `[h]:mm:ss` and ODS time cells return `time.Duration`.

Set `ReaderOptions.PreserveDateTimeFormatting` to return XLSX date strings using the stored number format. Formatting follows Excelize, including its locale defaults. Built-in format 14 displays as `09-20-24` for September 20, 2024, rather than OpenSpout's default. This option does not format ODS dates.

### Preserve empty rows

Set `ReaderOptions.PreserveEmptyRows` to include blank CSV records and spreadsheet rows within the stored range. Leading and interior empty cells retain their positions. Spreadsheet rows omit trailing empty cells, while keyed rows pad to the header width.

### Using an alternative delimiter, enclosure or encoding

CSV defaults to a comma delimiter, double quote enclosure and UTF-8 encoding. Use options to change them:

```go
reader, err := simpleexcel.NewReader(pathToCSV, simpleexcel.ReaderOptions{
    Delimiter: ';',
    Enclosure: '\'',
    Encoding:  "SHIFT_JIS",
})
```

Encoding labels follow the WHATWG registry. Conversion is incremental, and a decoded BOM is removed. Delimiter and enclosure must be distinct Unicode runes other than NUL, CR, LF or the Unicode replacement character. Malformed quoted fields return errors rather than silently discarding data.
