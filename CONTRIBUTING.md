# Contributing

This repo is a **multi-module monorepo**: each top-level concern is its own Go
module with its own `go.mod` and is versioned independently. A Go workspace
(`go.work`) ties them together for local development so they resolve each other
without published tags.

## Repository structure

```
go-utils/
├── go.work                 # workspace: lists every module (committed)
├── go.work.sum             # workspace checksums (committed)
├── Makefile                # dev + release automation
├── README.md               # module index + versioning overview
├── CONTRIBUTING.md         # this file
├── .github/workflows/ci.yml
│
├── errors/                 # module: github.com/okysetiawan/go-utils/errors
│   ├── go.mod              #   stdlib only — the foundation, no external deps
│   ├── code.go            #   Code type + HTTP status mapping
│   ├── errors.go          #   Error type, constructors, helpers
│   └── multi.go           #   MultiError aggregator
│
├── grpc/                   # module: github.com/okysetiawan/go-utils/grpc
│   ├── go.mod              #   depends on errors + google.golang.org/grpc
│   └── interceptor/        #   package interceptor
│       ├── errors.go      #     unary/stream error-converting interceptors
│       └── grpccodes.go   #     Code -> gRPC code mapping
│
└── http/
    └── echo/
        ├── v4/             # module: .../http/echo/v4 (labstack/echo/v4)
        │   ├── go.mod
        │   └── handler.go
        └── v5/             # module: .../http/echo/v5 (labstack/echo/v5)
            ├── go.mod
            └── handler.go
```

### Design rules

1. **`errors` stays dependency-free.** It is the foundation every other module
   imports. Never add an external dependency to it. Transport-specific code
   (gRPC codes, Echo handlers) lives in the module for that transport.
2. **One module per external dependency boundary.** A consumer importing
   `errors` must not transitively pull in gRPC or Echo. That is the whole reason
   for the split.
3. **Each module declares its own minimum Go version.** Let `go mod tidy` set
   the `go` directive to whatever that module's dependencies require — do not
   force them all to match. (`errors` is intentionally the lowest so it stays
   broadly importable.)
4. **Dependent modules use a `replace` directive** pointing at the local
   `errors` during development. These are dropped at release time (see below).

## Day-to-day development

The workspace makes every module resolve the local copies of its siblings.

```sh
make tidy      # go mod tidy for every module
make test      # go test for every module (workspace mode)
make build     # go build for every module
make vet       # go vet for every module
make test-ci   # go test -race per module with GOWORK=off (mirrors CI exactly)
```

Run `make test-ci` before pushing: it exercises each module in isolation, the
way an external consumer imports it, which the workspace would otherwise mask.

## SOP: adding a new module

Example: add `http/gin` (a Gin error handler).

1. **Create the directory and code.**
   ```sh
   mkdir -p http/gin
   # add http/gin/handler.go, package gin
   ```
2. **Init the module** with the full import path:
   ```sh
   cd http/gin
   go mod init github.com/okysetiawan/go-utils/http/gin
   ```
3. **Wire up the local `errors` dependency** (if it uses errors):
   ```sh
   go mod edit -replace github.com/okysetiawan/go-utils/errors=../../errors
   go mod edit -require github.com/okysetiawan/go-utils/errors@v0.0.0
   ```
   Adjust the `../../errors` relative path to match the new module's depth.
4. **Register it in the workspace** (root):
   ```sh
   cd ../..
   go work use ./http/gin
   ```
5. **Add it to the `MODULES` list** in the `Makefile` and to the **matrix** in
   `.github/workflows/ci.yml`.
6. **Add tests**, then:
   ```sh
   make tidy
   make test-ci
   ```
7. Update the module table in `README.md`.

## SOP: changing an existing module

- **Adding a dependency:** edit the code, then `make tidy`. If the new dep
  raises the module's minimum Go version, that is expected — leave it.
- **Changing the public API of `errors`:** this ripples to every dependent
  module. Run `make test-ci` (not just `make test`) so the dependents are
  rebuilt against the change. Treat removed/renamed exported symbols as a
  breaking change and bump the minor/major version accordingly.
- **Never** add an external dependency to `errors`.

## SOP: releasing

Modules are tagged with a **path-prefixed tag** (`errors/v0.1.0`,
`grpc/v0.1.0`, …) using **coordinated versioning** — all modules released at the
same `VERSION`.

**Order matters.** The dependent modules require `errors`, so `errors` must be
tagged and pushed *first* — otherwise `go mod tidy` in step 2 cannot resolve
`errors@VERSION` from the module proxy. Run the steps in order:

```sh
# 1. tag + push the base module first (it has no dependencies)
make release-base VERSION=v0.1.0

# 2. point the dependents at errors@v0.1.0, drop their dev replace, re-tidy
#    (only works now that errors/v0.1.0 is pushed)
make prepare VERSION=v0.1.0

# 3. review and commit the dependents' go.mod / go.sum changes
git add -A && git commit -m "chore: release v0.1.0"

# 4. tag + push the dependent modules
make release-deps VERSION=v0.1.0

# 5. restore the replace directives so workspace dev keeps working
make dev-restore
git add -A && git commit -m "chore: restore replace directives after v0.1.0"
```

> First release is just this with `VERSION=v0.1.0` (or `v0.0.1`). There is no
> special bootstrap — `release-base` creates the very first `errors` tag, which
> `prepare` then resolves.

### Why the replace dance?

`replace` directives are ignored by external consumers (Go honours `replace`
only in the main module), so a published module must carry a real `require`
version that resolves from the proxy — not the `v0.0.0` placeholder used during
development. `make prepare` performs that swap; `make dev-restore` puts the
local `replace` back afterward.
