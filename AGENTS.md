# Spatie Go package

This repository is a reusable Go module, not an application. Keep the public API at the module root. Add `internal/` or domain subpackages only when the implementation needs them. Do not add a `src/` folder or an empty `cmd/` application.

Load `.agents/skills/writing-spatie-go-packages/SKILL.md` when implementing or reviewing this module. PHP behavior and customization points define a port's contract. Rust ports are implementation references, not proof of PHP parity.

Run `gofmt -w .`, `go vet ./...`, `go mod tidy -diff` and `go test -race ./...`. Keep `go.sum` when dependencies exist. Do not commit local workspace paths or credentials.

Preserve README headings and the support-us ad. Port the PHP docs hierarchy and wording, changing examples and language-specific details for Go. Docs use `main` as `v1`, independently of release versions. Use no semicolons in prose and do not post to social media.

First release is `v0.1.0`. Subsequent releases are consecutive patches only, even for breaking changes. Use the checked release workflow and never move or delete published tags. Merge only after CI is green and delete merged branches. GitHub Discussions must be on, Projects and Wiki off. GitHub admin scripts use the personal `GITHUB_ENVIRONMENTS_TOKEN` secret.
