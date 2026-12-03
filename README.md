# Read and write simple Excel and CSV files in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/simple-excel-go?style=flat-square)](https://github.com/spatie/simple-excel-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/simple-excel-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/simple-excel-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/simple-excel-go.svg)](https://pkg.go.dev/github.com/spatie/simple-excel-go)

This package allows you to easily read and write simple Excel, CSV and ODS files. Rows are exposed as Go iterators, so you can process them without collecting the entire result.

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

Import `context`, `fmt` and `github.com/spatie/simple-excel-go`. The file extension selects the format. CSV and ODS reads stream records. Typed XLSX reads retain worksheet data and shared strings in memory. All writers process rows incrementally, with temporary disk storage for spreadsheet exports.

## Support us

[<img src="https://spatie.be/github-ad-image/simple-excel-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/simple-excel-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/simple-excel-go@v0.1.1
```

## Usage

```go
import simpleexcel "github.com/spatie/simple-excel-go"

func exportPeople() error {
    writer, err := simpleexcel.NewWriter("people.xlsx")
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

Always close writers explicitly to receive finalization errors. A `Row` keeps column order without relying on map iteration. Reader and writer options expose format configuration, native XLSX layout, native ODS styles and replaceable engines.

See the [documentation](https://spatie.be/docs/simple-excel-go/v1/introduction), including [reading files](docs/reading-files.md) and [writing files](docs/writing-files.md).

## Testing

```sh
go vet ./...
staticcheck ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/simple-excel-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
