# Development tools

This nested Go module pins repository-only tools without adding their
dependencies to the OpenAI SDK module graph.

CI runs `golangci-lint` and `govulncheck` from this module. The compatibility
check uses `apidiff` from the base revision to compare exported Go APIs.
Dependabot monitors the module weekly. To update the tools manually, run:

```sh
cd tools
go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
go get -tool golang.org/x/exp/cmd/apidiff@latest
go get -tool golang.org/x/vuln/cmd/govulncheck@latest
go mod tidy
```

Do not import packages from this module into the SDK.
