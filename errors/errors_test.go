package errors_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/okysetiawan/go-utils/errors"
)

func TestCodeMappings(t *testing.T) {
	cases := []struct {
		code errors.Code
		http int
		name string
	}{
		{errors.CodeBadRequest, http.StatusBadRequest, "bad_request"},
		{errors.CodeUnauthorized, http.StatusUnauthorized, "unauthorized"},
		{errors.CodeForbidden, http.StatusForbidden, "forbidden"},
		{errors.CodeNotFound, http.StatusNotFound, "not_found"},
		{errors.CodeConflict, http.StatusConflict, "conflict"},
		{errors.CodeTimeout, http.StatusGatewayTimeout, "timeout"},
		{errors.CodeCanceled, errors.StatusClientClosedRequest, "canceled"},
		{errors.CodeUnavailable, http.StatusServiceUnavailable, "service_unavailable"},
		{errors.CodeInternal, http.StatusInternalServerError, "internal"},
		{errors.CodeUnknown, http.StatusInternalServerError, "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.code.HTTPStatus(); got != c.http {
				t.Errorf("HTTPStatus() = %d, want %d", got, c.http)
			}
			if got := c.code.String(); got != c.name {
				t.Errorf("String() = %q, want %q", got, c.name)
			}
		})
	}
}

func TestConstructorsCarryCodeAndMessage(t *testing.T) {
	cases := []struct {
		err  *errors.Error
		code errors.Code
	}{
		{errors.BadRequest("nope"), errors.CodeBadRequest},
		{errors.Unauthorized("nope"), errors.CodeUnauthorized},
		{errors.Forbidden("nope"), errors.CodeForbidden},
		{errors.NotFound("nope"), errors.CodeNotFound},
		{errors.Conflict("nope"), errors.CodeConflict},
		{errors.Timeout("nope"), errors.CodeTimeout},
		{errors.Canceled("nope"), errors.CodeCanceled},
		{errors.Unavailable("nope"), errors.CodeUnavailable},
		{errors.Internal("nope"), errors.CodeInternal},
	}
	for _, c := range cases {
		if c.err.Code() != c.code {
			t.Errorf("Code() = %v, want %v", c.err.Code(), c.code)
		}
		if c.err.Message() != "nope" {
			t.Errorf("Message() = %q, want %q", c.err.Message(), "nope")
		}
		if c.err.HTTPStatus() != c.code.HTTPStatus() {
			t.Errorf("HTTPStatus() = %d, want %d", c.err.HTTPStatus(), c.code.HTTPStatus())
		}
	}
}

func TestNewEmptyMessageUsesDefault(t *testing.T) {
	e := errors.Internal("")
	if e.Message() != "internal server error" {
		t.Errorf("Message() = %q, want default", e.Message())
	}
}

func TestWrapHidesCauseFromPublicMessage(t *testing.T) {
	cause := stderrors.New("connection refused to db at 10.0.0.5")
	e := errors.Wrap(cause, errors.CodeInternal, "could not save guest")

	if e.Message() != "could not save guest" {
		t.Errorf("Message() = %q, want public message", e.Message())
	}
	if got := e.Message(); got == cause.Error() {
		t.Errorf("public message leaked cause")
	}
	if !stderrors.Is(e, cause) {
		t.Errorf("errors.Is(e, cause) = false, want true")
	}
	if got := e.Error(); got == "" || !contains(got, "connection refused") {
		t.Errorf("Error() = %q, want it to include cause for debugging", got)
	}
}

func TestWrapNilReturnsNil(t *testing.T) {
	if e := errors.Wrap(nil, errors.CodeInternal, "x"); e != nil {
		t.Errorf("Wrap(nil, ...) = %v, want nil", e)
	}
	if e := errors.Wrapf(nil, errors.CodeInternal, "x %d", 1); e != nil {
		t.Errorf("Wrapf(nil, ...) = %v, want nil", e)
	}
}

func TestWithDebugKeepsPublicMessageButRecordsDetail(t *testing.T) {
	e := errors.Internal("").WithDebugf("load wedding %s: boom", "wed-123")

	if e.Message() != "internal server error" {
		t.Errorf("Message() = %q, want unchanged public message", e.Message())
	}
	if !contains(e.Error(), "load wedding wed-123: boom") {
		t.Errorf("Error() = %q, want debug detail", e.Error())
	}
}

func TestWithDebugChainsCause(t *testing.T) {
	cause := stderrors.New("root cause")
	e := errors.Wrap(cause, errors.CodeInternal, "public").WithDebug("while doing X")

	if !stderrors.Is(e, cause) {
		t.Errorf("WithDebug dropped the original cause from the chain")
	}
	if !contains(e.Error(), "while doing X") || !contains(e.Error(), "root cause") {
		t.Errorf("Error() = %q, want both debug context and root cause", e.Error())
	}
}

func TestWithDebugNilReceiver(t *testing.T) {
	var e *errors.Error
	if got := e.WithDebug("x"); got != nil {
		t.Errorf("nil.WithDebug() = %v, want nil", got)
	}
}

func TestIsMatchesByCode(t *testing.T) {
	err := errors.NotFound("guest not found")
	if !stderrors.Is(err, errors.NotFound("")) {
		t.Errorf("errors.Is by code = false, want true")
	}
	if stderrors.Is(err, errors.BadRequest("")) {
		t.Errorf("errors.Is across codes = true, want false")
	}
}

func TestCodeOf(t *testing.T) {
	if got := errors.CodeOf(nil); got != errors.CodeUnknown {
		t.Errorf("CodeOf(nil) = %v, want CodeUnknown", got)
	}
	if got := errors.CodeOf(errors.BadRequest("x")); got != errors.CodeBadRequest {
		t.Errorf("CodeOf(*Error) = %v, want CodeBadRequest", got)
	}
	wrapped := fmt.Errorf("outer: %w", errors.Forbidden("x"))
	if got := errors.CodeOf(wrapped); got != errors.CodeForbidden {
		t.Errorf("CodeOf(wrapped) = %v, want CodeForbidden", got)
	}
	if got := errors.CodeOf(context.Canceled); got != errors.CodeCanceled {
		t.Errorf("CodeOf(context.Canceled) = %v, want CodeCanceled", got)
	}
	if got := errors.CodeOf(context.DeadlineExceeded); got != errors.CodeTimeout {
		t.Errorf("CodeOf(context.DeadlineExceeded) = %v, want CodeTimeout", got)
	}
	if got := errors.CodeOf(stderrors.New("boom")); got != errors.CodeInternal {
		t.Errorf("CodeOf(plain) = %v, want CodeInternal", got)
	}
}

func TestHelpersOnArbitraryError(t *testing.T) {
	plain := stderrors.New("db exploded: secret detail")

	if got := errors.HTTPStatusOf(plain); got != http.StatusInternalServerError {
		t.Errorf("HTTPStatusOf(plain) = %d, want 500", got)
	}
	if got := errors.MessageOf(plain); got != "internal server error" {
		t.Errorf("MessageOf(plain) = %q, want safe default", got)
	}
	if got := errors.MessageOf(errors.BadRequest("missing field name")); got != "missing field name" {
		t.Errorf("MessageOf(*Error) = %q, want public message", got)
	}
}

func TestHelpersOnNil(t *testing.T) {
	if got := errors.HTTPStatusOf(nil); got != 0 {
		t.Errorf("HTTPStatusOf(nil) = %d, want 0", got)
	}
	if got := errors.MessageOf(nil); got != "" {
		t.Errorf("MessageOf(nil) = %q, want empty", got)
	}
	if got := errors.CodeOf(nil); got != errors.CodeUnknown {
		t.Errorf("CodeOf(nil) = %v, want CodeUnknown", got)
	}
}

func TestHasCode(t *testing.T) {
	if !errors.HasCode(errors.Timeout("x"), errors.CodeTimeout) {
		t.Errorf("HasCode = false, want true")
	}
	if errors.HasCode(stderrors.New("x"), errors.CodeTimeout) {
		t.Errorf("HasCode(plain, Timeout) = true, want false")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
