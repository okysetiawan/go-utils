// Package errors provides a transport-agnostic error type for the wedding-hub
// services. Each error carries:
//
//   - a Code that maps to both an HTTP status and a gRPC code,
//   - a public message that is safe to return to clients, and
//   - an optional wrapped cause that stays hidden from clients but is available
//     for logging and debugging (via Error/Unwrap).
//
// The split between the public message and the hidden cause lets handlers
// return a safe, stable message to the client while preserving the underlying
// detail for logs. Typical use:
//
//	if err := repo.Load(ctx, id); err != nil {
//		return errors.Wrap(err, errors.CodeInternal, "failed to load wedding")
//	}
//
// or, to keep a generic public message while attaching debug-only context:
//
//	return errors.Internal("").WithDebugf("load wedding %s: %v", id, err)
package errors

import (
	"context"
	stderrors "errors"
	"fmt"

	"google.golang.org/grpc/codes"
)

// Error is the package error type. The zero value is not useful; construct one
// with New, the per-code helpers, or Wrap.
type Error struct {
	code  Code
	msg   string // public message, safe to expose to clients
	cause error  // underlying cause, for logs/debugging only — never exposed to clients
}

// New creates an Error with the given code and public message. If msg is empty,
// the code's default message is used.
func New(code Code, msg string) *Error {
	if msg == "" {
		msg = code.defaultMessage()
	}
	return &Error{code: code, msg: msg}
}

// Newf is like New with a formatted public message. Beware: do not embed
// sensitive internal detail in the public message — use WithDebugf for that.
func Newf(code Code, format string, args ...any) *Error {
	return &Error{code: code, msg: fmt.Sprintf(format, args...)}
}

// Wrap wraps cause with the given code and public message. The cause is hidden
// from Message but is exposed through Error and Unwrap for debugging. If msg is
// empty the code's default message is used. Wrap returns nil when cause is nil,
// so it is safe to write `return errors.Wrap(err, ...)`.
func Wrap(cause error, code Code, msg string) *Error {
	if cause == nil {
		return nil
	}
	if msg == "" {
		msg = code.defaultMessage()
	}
	return &Error{code: code, msg: msg, cause: cause}
}

// Wrapf is like Wrap with a formatted public message.
func Wrapf(cause error, code Code, format string, args ...any) *Error {
	if cause == nil {
		return nil
	}
	return &Error{code: code, msg: fmt.Sprintf(format, args...), cause: cause}
}

// WithDebug returns a copy of e with msg attached to the hidden cause. The
// public message is unchanged, so this is the way to record debugging context
// without leaking it to clients. It returns nil when e is nil.
func (e *Error) WithDebug(msg string) *Error {
	if e == nil {
		return nil
	}
	clone := *e
	if clone.cause == nil {
		clone.cause = stderrors.New(msg)
	} else {
		clone.cause = fmt.Errorf("%s: %w", msg, clone.cause)
	}
	return &clone
}

// WithDebugf is like WithDebug with a formatted message.
func (e *Error) WithDebugf(format string, args ...any) *Error {
	return e.WithDebug(fmt.Sprintf(format, args...))
}

// Error implements the error interface. It includes the hidden cause and is
// intended for logs and debugging, not for client responses — use Message for
// that.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.code, e.msg, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.code, e.msg)
}

// Unwrap returns the hidden cause, enabling errors.Is/errors.As traversal.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Is reports whether target is an *Error with the same Code. This lets callers
// match by classification, e.g. errors.Is(err, errors.NotFound("")).
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.code == t.code
}

// Code returns the error's Code.
func (e *Error) Code() Code { return e.code }

// Message returns the public, safe-to-expose message.
func (e *Error) Message() string { return e.msg }

// HTTPStatus returns the HTTP status for the error's Code.
func (e *Error) HTTPStatus() int { return e.code.HTTPStatus() }

// GRPCCode returns the gRPC code for the error's Code.
func (e *Error) GRPCCode() codes.Code { return e.code.GRPCCode() }

// Per-code constructors for the common cases.

// BadRequest creates a CodeBadRequest error.
func BadRequest(msg string) *Error { return New(CodeBadRequest, msg) }

// Unauthorized creates a CodeUnauthorized error.
func Unauthorized(msg string) *Error { return New(CodeUnauthorized, msg) }

// Forbidden creates a CodeForbidden error.
func Forbidden(msg string) *Error { return New(CodeForbidden, msg) }

// NotFound creates a CodeNotFound error.
func NotFound(msg string) *Error { return New(CodeNotFound, msg) }

// Conflict creates a CodeConflict error.
func Conflict(msg string) *Error { return New(CodeConflict, msg) }

// Timeout creates a CodeTimeout error.
func Timeout(msg string) *Error { return New(CodeTimeout, msg) }

// Canceled creates a CodeCanceled error.
func Canceled(msg string) *Error { return New(CodeCanceled, msg) }

// Unavailable creates a CodeUnavailable error.
func Unavailable(msg string) *Error { return New(CodeUnavailable, msg) }

// Internal creates a CodeInternal error.
func Internal(msg string) *Error { return New(CodeInternal, msg) }

// CodeOf resolves the Code of err. It unwraps the chain looking for an *Error,
// recognises context.Canceled and context.DeadlineExceeded, and otherwise
// returns CodeInternal. CodeOf(nil) returns CodeUnknown.
func CodeOf(err error) Code {
	if err == nil {
		return CodeUnknown
	}
	var e *Error
	if stderrors.As(err, &e) {
		return e.code
	}
	switch {
	case stderrors.Is(err, context.Canceled):
		return CodeCanceled
	case stderrors.Is(err, context.DeadlineExceeded):
		return CodeTimeout
	default:
		return CodeInternal
	}
}

// HTTPStatusOf returns the HTTP status for any error, using CodeOf.
func HTTPStatusOf(err error) int { return CodeOf(err).HTTPStatus() }

// GRPCCodeOf returns the gRPC code for any error, using CodeOf.
func GRPCCodeOf(err error) codes.Code { return CodeOf(err).GRPCCode() }

// MessageOf returns the public message for err. For errors that are not *Error
// it returns the default message for the resolved code, so internal details are
// never leaked to clients.
func MessageOf(err error) string {
	var e *Error
	if stderrors.As(err, &e) {
		return e.msg
	}
	return CodeOf(err).defaultMessage()
}

// HasCode reports whether err resolves to the given code.
func HasCode(err error, code Code) bool { return CodeOf(err) == code }
