---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer. After publication:

```sh
go get github.com/{{owner}}/{{repository}}@v0.1.0
```

During development, run `go work init . ../{{repository}}` from a neighboring application. Do not commit a local `replace` directive.
