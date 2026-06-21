# errors

Transport-agnostic error type that carries a classification code, a public client-safe message, and an optional hidden cause for logging.

## Install

```
go get github.com/okysetiawan/go-utils
```

```go
import "github.com/okysetiawan/go-utils/errors"
```

## Constructing errors

Use a per-code helper when the message is static:

```go
err := errors.NotFound("guest not found")
err := errors.BadRequest("email is required")
err := errors.Internal("") // uses default message "internal server error"
```

Use `New` / `Newf` when you need to choose the code dynamically or format the message:

```go
err := errors.New(errors.CodeNotFound, "wedding not found")
err := errors.Newf(errors.CodeBadRequest, "field %q is required", fieldName)
```

## Wrapping errors

`Wrap` attaches a public message and a code to an existing error. The original error is hidden from clients but stays available via `errors.Is` / `errors.As` and appears in `Error()` for logging.

```go
if err := repo.Load(ctx, id); err != nil {
    return errors.Wrap(err, errors.CodeInternal, "failed to load wedding")
}
```

`Wrap` returns `nil` when `cause` is `nil`, so it is safe to write:

```go
return errors.Wrap(err, errors.CodeNotFound, "guest not found")
```

Use `Wrapf` for a formatted public message:

```go
return errors.Wrapf(err, errors.CodeNotFound, "guest %s not found", id)
```

## Adding debug context without leaking it

`WithDebug` / `WithDebugf` attach extra detail to the hidden cause. The public message is unchanged, so internal information never reaches clients.

```go
return errors.Internal("").WithDebugf("load wedding %s: %v", id, err)
```

You can chain it onto `Wrap`:

```go
return errors.Wrap(err, errors.CodeInternal, "could not save guest").
    WithDebugf("upsert failed on table %s", tableName)
```

## Extracting the code and message

```go
// Code — use to branch on error classification
code := errors.CodeOf(err)        // works on any error, not just *Error
switch code {
case errors.CodeNotFound:
    // handle 404
case errors.CodeBadRequest:
    // handle 400
}

// Or check a single code
if errors.HasCode(err, errors.CodeNotFound) { ... }

// Public message — safe to return to the client
msg := errors.MessageOf(err)      // falls back to the code's default for non-*Error

// On a *Error directly
var e *errors.Error
if stdErrors.As(err, &e) {
    code := e.Code()
    msg  := e.Message()
}
```

## HTTP and gRPC transport

```go
// HTTP handler
w.WriteHeader(errors.HTTPStatusOf(err))
json.NewEncoder(w).Encode(map[string]string{"error": errors.MessageOf(err)})

// gRPC handler
return nil, status.Error(errors.GRPCCodeOf(err), errors.MessageOf(err))
```

## Code → HTTP status → gRPC code mapping

| Code | HTTP | gRPC |
|------|------|------|
| `CodeBadRequest` | 400 | `InvalidArgument` |
| `CodeUnauthorized` | 401 | `Unauthenticated` |
| `CodeForbidden` | 403 | `PermissionDenied` |
| `CodeNotFound` | 404 | `NotFound` |
| `CodeConflict` | 409 | `AlreadyExists` |
| `CodeTimeout` | 504 | `DeadlineExceeded` |
| `CodeCanceled` | 499 | `Canceled` |
| `CodeUnavailable` | 503 | `Unavailable` |
| `CodeInternal` | 500 | `Internal` |
| `CodeUnknown` | 500 | `Unknown` |

`context.Canceled` and `context.DeadlineExceeded` are recognised by `CodeOf` and mapped to `CodeCanceled` / `CodeTimeout` automatically.