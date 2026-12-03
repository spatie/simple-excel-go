---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` and `staticcheck ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed. Format code with `gofmt -w .`.
