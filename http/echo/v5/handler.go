// Package echo provides an Echo v5 HTTP error handler that converts
// *errors.Error values into a JSON response with the appropriate HTTP status
// and a safe public message.
package echo

import (
	echofw "github.com/labstack/echo/v5"

	"github.com/okysetiawan/go-utils/errors"
)

// errorResponse is the default JSON body written for an error response. It is
// an implementation detail of the default handler; supply WithBody to use your
// own shape.
type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// BodyFunc builds the response body for an error. It receives the resolved
// public code and message (already safe to expose) and the original error, and
// returns whatever value should be serialised as JSON. Use it to plug in your
// own response envelope.
type BodyFunc func(code, message string, err error) any

func defaultBody(code, message string, _ error) any {
	return errorResponse{Code: code, Message: message}
}

type config struct {
	body BodyFunc
}

// Option configures the error handler.
type Option func(*config)

// WithBody overrides the default ErrorResponse body with a custom builder.
// A nil builder is ignored.
func WithBody(fn BodyFunc) Option {
	return func(c *config) {
		if fn != nil {
			c.body = fn
		}
	}
}

// ErrorHTTPHandler returns an echo v5 HTTPErrorHandler that maps any error to
// the correct HTTP status and public message using the errors package. Internal
// error details are never exposed to the client. The HTTP status is always
// derived from the error's Code; only the body shape is configurable.
//
// Register it on your Echo instance:
//
//	e := echo.New()
//	e.HTTPErrorHandler = echoerr.ErrorHTTPHandler()
//
// or with a custom body:
//
//	e.HTTPErrorHandler = echoerr.ErrorHTTPHandler(echoerr.WithBody(
//		func(code, message string, _ error) any {
//			return MyEnvelope{Error: code, Detail: message}
//		},
//	))
func ErrorHTTPHandler(opts ...Option) func(*echofw.Context, error) {
	cfg := config{body: defaultBody}
	for _, o := range opts {
		o(&cfg)
	}
	return func(c *echofw.Context, err error) {
		if r, _ := echofw.UnwrapResponse(c.Response()); r != nil && r.Committed {
			return
		}
		_ = c.JSON(
			errors.HTTPStatusOf(err),
			cfg.body(errors.CodeOf(err).String(), errors.MessageOf(err), err),
		)
	}
}
