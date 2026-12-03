---
title: Installation and setup
weight: 2
---

You can install the package with Go 1.27 or newer:

```sh
go get github.com/spatie/simple-excel-go@v0.1.1
```

Import the module using its package name:

```go
import simpleexcel "github.com/spatie/simple-excel-go"
```

No Laravel application or external spreadsheet program is required. XLSX support uses [Excelize](https://github.com/qax-os/excelize). CSV and ODS are supported too. Legacy XLS files are not supported.
