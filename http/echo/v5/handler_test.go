package echo_test

import (
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"testing"

	echofw "github.com/labstack/echo/v5"

	"github.com/okysetiawan/go-utils/errors"
	echoerr "github.com/okysetiawan/go-utils/http/echo/v5"
)

// defaultResponse mirrors the JSON contract of the default error body.
type defaultResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func handle(t *testing.T, h func(*echofw.Context, error), err error) *httptest.ResponseRecorder {
	t.Helper()
	e := echofw.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
	h(c, err)
	return rec
}

func TestErrorHTTPHandler_DefaultBody(t *testing.T) {
	rec := handle(t, echoerr.ErrorHTTPHandler(), errors.NotFound("guest not found"))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	var body defaultResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Code != "not_found" || body.Message != "guest not found" {
		t.Errorf("body = %+v, want {not_found, guest not found}", body)
	}
}

func TestErrorHTTPHandler_PlainErrorHidesDetail(t *testing.T) {
	rec := handle(t, echoerr.ErrorHTTPHandler(), stderrors.New("secret db detail"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	var body defaultResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Message != "internal server error" {
		t.Errorf("message = %q, want safe default", body.Message)
	}
}

func TestErrorHTTPHandler_CustomBody(t *testing.T) {
	type envelope struct {
		Err    string `json:"err"`
		Detail string `json:"detail"`
	}
	h := echoerr.ErrorHTTPHandler(echoerr.WithBody(func(code, message string, _ error) any {
		return envelope{Err: code, Detail: message}
	}))
	rec := handle(t, h, errors.BadRequest("bad input"))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	var body envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Err != "bad_request" || body.Detail != "bad input" {
		t.Errorf("body = %+v, want custom envelope", body)
	}
}
