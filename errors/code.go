package errors

import "net/http"

// Code is a transport-agnostic classification of an error. Each Code maps to an
// HTTP status (see HTTPStatus). Transport-specific mappings such as gRPC codes
// live in their own packages so this package stays dependency-free.
type Code uint8

const (
	// CodeUnknown is the zero value and is treated as an internal error.
	CodeUnknown Code = iota
	// CodeBadRequest is an invalid or malformed request.
	CodeBadRequest
	// CodeUnauthorized means the caller is not authenticated.
	CodeUnauthorized
	// CodeForbidden means the caller is authenticated but not allowed.
	CodeForbidden
	// CodeNotFound means the requested resource does not exist.
	CodeNotFound
	// CodeConflict means the request conflicts with current state.
	CodeConflict
	// CodeTimeout means a deadline elapsed before completion.
	CodeTimeout
	// CodeCanceled means the operation was canceled, typically by the caller.
	CodeCanceled
	// CodeUnavailable means the service is currently unavailable.
	CodeUnavailable
	// CodeInternal is an unexpected server-side error.
	CodeInternal
)

// StatusClientClosedRequest is the non-standard HTTP status (popularised by
// nginx) returned when the client cancels the request before the server
// responds. net/http does not define it.
const StatusClientClosedRequest = 499

// String returns a stable, snake_case name for the code, suitable for logs and
// machine-readable error responses.
func (c Code) String() string {
	switch c {
	case CodeBadRequest:
		return "bad_request"
	case CodeUnauthorized:
		return "unauthorized"
	case CodeForbidden:
		return "forbidden"
	case CodeNotFound:
		return "not_found"
	case CodeConflict:
		return "conflict"
	case CodeTimeout:
		return "timeout"
	case CodeCanceled:
		return "canceled"
	case CodeUnavailable:
		return "service_unavailable"
	case CodeInternal:
		return "internal"
	default:
		return "unknown"
	}
}

// HTTPStatus maps the code to an HTTP status code.
func (c Code) HTTPStatus() int {
	switch c {
	case CodeBadRequest:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeTimeout:
		return http.StatusGatewayTimeout
	case CodeCanceled:
		return StatusClientClosedRequest
	case CodeUnavailable:
		return http.StatusServiceUnavailable
	default: // CodeInternal, CodeUnknown
		return http.StatusInternalServerError
	}
}

// defaultMessage is the public, safe-to-expose message for a code, used when the
// caller does not supply one. It must never contain internal detail.
func (c Code) defaultMessage() string {
	switch c {
	case CodeBadRequest:
		return "bad request"
	case CodeUnauthorized:
		return "unauthorized"
	case CodeForbidden:
		return "forbidden"
	case CodeNotFound:
		return "not found"
	case CodeConflict:
		return "conflict"
	case CodeTimeout:
		return "request timed out"
	case CodeCanceled:
		return "request canceled"
	case CodeUnavailable:
		return "service unavailable"
	default: // CodeInternal, CodeUnknown
		return "internal server error"
	}
}
