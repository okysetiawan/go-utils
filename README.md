# go-utils

A small collection of independently-versioned Go modules. Each lives in its own
directory with its own `go.mod`, so consumers only pull in the dependencies they
actually use.

## Modules

| Module | Import path | Depends on | Purpose |
|--------|-------------|------------|---------|
| errors | `github.com/okysetiawan/go-utils/errors` | stdlib only | Transport-agnostic error type with a Code, a client-safe message, a hidden cause, and a `MultiError` aggregator. |
| grpc | `github.com/okysetiawan/go-utils/grpc/interceptor` | errors, `google.golang.org/grpc` | Unary/stream server interceptors that convert errors into gRPC status errors. |
| http/echo/v4 | `github.com/okysetiawan/go-utils/http/echo/v4` | errors, `labstack/echo/v4` | Echo v4 HTTP error handler. |
| http/echo/v5 | `github.com/okysetiawan/go-utils/http/echo/v5` | errors, `labstack/echo/v5` | Echo v5 HTTP error handler. |

The `errors` module is the foundation and has **no external dependencies**.
Transport-specific code (gRPC codes, Echo handlers) lives in the other modules
so importing `errors` never drags in gRPC or Echo.

See each module's own README/godoc for usage:

- [`errors`](./errors/README.md)

## Local development

The repository uses a Go workspace (`go.work`) so all modules resolve each other
locally without published tags. Common tasks are in the `Makefile`:

```sh
make tidy    # go mod tidy for every module
make test    # go test ./... for every module
make build   # go build ./... for every module
```

## Versioning & releases

Each module is tagged independently using a path-prefixed tag
(`errors/vX.Y.Z`, `grpc/vX.Y.Z`, …). During development the dependent modules
use `replace` directives to point at the local `errors`; these are dropped at
release time. Because the dependents require `errors`, the base is tagged
**first** so it resolves from the proxy. The `Makefile` automates the sequence:

```sh
make release-base VERSION=v0.1.0   # 1. tag + push errors first
make prepare      VERSION=v0.1.0   # 2. point deps at errors@v0.1.0, drop replace, tidy
git add -A && git commit -m "chore: release v0.1.0"
make release-deps VERSION=v0.1.0   # 3. tag + push grpc, echo/v4, echo/v5
make dev-restore                   # 4. re-add replace directives for local dev
git add -A && git commit -m "chore: restore replace directives after v0.1.0"
```

See [CONTRIBUTING.md](./CONTRIBUTING.md) for the repository structure, the SOP for
adding or changing a module, and the full release procedure.
