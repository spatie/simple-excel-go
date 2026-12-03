---
title: Introduction
weight: 1
---

This package allows you to easily read and write simple Excel, CSV and ODS files.

Here's an example on how to read an Excel or CSV file:

```go
func printEmails(ctx context.Context) error {
    reader, err := simpleexcel.NewReader("people.csv")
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

Import `context`, `fmt` and `github.com/spatie/simple-excel-go`. Constructor and iteration errors return to the caller.

If the path ends with `.csv`, a CSV file is assumed. `.xlsx` selects Excel and `.ods` selects OpenDocument Spreadsheet. Use `ReaderOptions.Format` or `WriterOptions.Format` to override the extension.

Rows are read through an iterator. CSV and ODS read records incrementally. Typed XLSX reads retain worksheet data and shared strings in memory. CSV writes directly to an output buffer, while XLSX and ODS spool row data to temporary files. Collecting rows yourself retains them in memory for any format.

Start with [installation and setup](installation-and-setup), then read [reading files](reading-files) and [writing files](writing-files).
