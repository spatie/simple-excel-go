# Go package skeleton

Create a repository from this template, clone it, then run:

```sh
python3 configure.py --repository period-go --package-name period --description "Complex period comparisons for Go"
go mod tidy
gofmt -w .
go vet ./...
go test -race ./...
```

Requires Python 3.11+ and Go 1.27+. The configurator replaces module paths, package declarations, README links, docs metadata and environment prefixes, then removes itself and its template tests. It leaves upstream skills unchanged. It does not push or release anything. Add `--github` to configure Discussions, Projects, Wiki and branch deletion using the personal `GITHUB_ENVIRONMENTS_TOKEN` secret. No credential is stored in the repository.

Keep framework-independent modules free of Laravel dependencies. Use `spatie/package-template-laravel-go` when Laravel integration is part of the package's purpose.

Replace the greeting example with the real package and preserve the README headings and support-us ad. For ports, replace the sample docs with the PHP docs' page hierarchy and wording adapted for Go. The `v1` docs alias is independent of the `v0.1.x` module version.

CI generates a sample module on Linux, macOS and Windows, then runs formatting, vet, module verification and race-enabled tests. The configurator suite also checks generation and patch-only release sequencing. Generated modules keep the CI and manual release workflows. The unconfigured template refuses releases.

The release workflow requires green CI for the exact main commit and permits `v0.1.0` followed only by consecutive patch versions. Go modules are distributed through Git tags, not a registry upload. See [releasing](docs/releasing.md).
