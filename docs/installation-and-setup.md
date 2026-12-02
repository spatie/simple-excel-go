---
title: Installation and setup
weight: 2
---

You can install the package with Go 1.27 or newer:

```sh
go get github.com/spatie/simple-excel-go@v0.1.0
```

Import the module using its package name:

```go
import simpleexcel "github.com/spatie/simple-excel-go"
```

No Laravel application or external spreadsheet program is required. XLSX support uses [Excelize](https://github.com/qax-os/excelize). CSV and ODS use Go's buffered I/O, ZIP and XML packages. Character encoding conversion uses `golang.org/x/text`.

## Differences from PHP

The PHP package's README contains its usage guide. These docs keep that guide's reading and writing sections, with Go examples. The Rust port was a reference for typed values, formula handling and format-specific memory limits.

- Go iterators replace Laravel LazyCollections. Stop iteration with `break`, and handle the error returned alongside each row.
- `Row` has ordered `Headers` and `Values` slices. CSV values are strings. Spreadsheet values may also be numbers, booleans, `time.Time`, `time.Duration` or `Formula`. Duplicate headers remain in the slices, while `Get` returns the last matching value.
- Configure CSV delimiter, enclosure, encoding and other format settings with `ReaderOptions` or `WriterOptions`. Trimming and filtering remain chainable reader methods.
- Use `ReaderOptions.ConfigureXLSX`, `Writer.XLSX()` and native ODS styles instead of OpenSpout objects. Replace whole engines through `ReaderOptions.Open` or `WriterOptions.Backend` when you need other format behavior. There are no package-specific models, jobs or profiles.
- Call `Writer.Close()` explicitly. Go garbage collection does not finalize files. `NewStreamWriter` accepts an `io.Writer` and never exits your application or sets HTTP headers.
- XLSX formatting follows Excelize's number-format rules. Locale-dependent built-in formats can display differently from OpenSpout. ODS dates remain typed values. `PreserveDateTimeFormatting` applies only to XLSX.

Only CSV, XLSX and ODS are supported, as in PHP. Legacy binary XLS files are not supported. See the reading and writing pages for memory and formula details.
