package interceptor_test

import (
	"context"
	stderrors "errors"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/okysetiawan/go-utils/errors"
	"github.com/okysetiawan/go-utils/grpc/interceptor"
)

// --- helpers -----------------------------------------------------------------

func unaryHandler(err error) grpc.UnaryHandler {
	return func(_ context.Context, _ any) (any, error) { return nil, err }
}

func assertStatus(t *testing.T, err error, wantCode codes.Code, wantMsg string) {
	t.Helper()
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("err is not a gRPC status error: %v", err)
	}
	if st.Code() != wantCode {
		t.Errorf("code = %v, want %v", st.Code(), wantCode)
	}
	if st.Message() != wantMsg {
		t.Errorf("message = %q, want %q", st.Message(), wantMsg)
	}
}

// --- GRPCCodeOf --------------------------------------------------------------

func TestGRPCCodeOf_Mappings(t *testing.T) {
	cases := []struct {
		err      error
		wantCode codes.Code
	}{
		{errors.BadRequest("x"), codes.InvalidArgument},
		{errors.Unauthorized("x"), codes.Unauthenticated},
		{errors.Forbidden("x"), codes.PermissionDenied},
		{errors.NotFound("x"), codes.NotFound},
		{errors.Conflict("x"), codes.AlreadyExists},
		{errors.Timeout("x"), codes.DeadlineExceeded},
		{errors.Canceled("x"), codes.Canceled},
		{errors.Unavailable("x"), codes.Unavailable},
		{errors.Internal("x"), codes.Internal},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{stderrors.New("plain"), codes.Internal},
	}
	for _, c := range cases {
		if got := interceptor.GRPCCodeOf(c.err); got != c.wantCode {
			t.Errorf("GRPCCodeOf(%v) = %v, want %v", c.err, got, c.wantCode)
		}
	}
}

// --- unary -------------------------------------------------------------------

func TestErrorUnaryInterceptor_NilError(t *testing.T) {
	i := interceptor.ErrorUnaryServer()
	_, err := i(context.Background(), nil, nil, unaryHandler(nil))
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestErrorUnaryInterceptor_ConvertsCustomError(t *testing.T) {
	cases := []struct {
		err      *errors.Error
		wantCode codes.Code
		wantMsg  string
	}{
		{errors.NotFound("guest not found"), codes.NotFound, "guest not found"},
		{errors.BadRequest("email required"), codes.InvalidArgument, "email required"},
		{errors.Internal(""), codes.Internal, "internal server error"},
		{errors.Unauthorized(""), codes.Unauthenticated, "unauthorized"},
		{errors.Forbidden(""), codes.PermissionDenied, "forbidden"},
		{errors.Conflict("duplicate entry"), codes.AlreadyExists, "duplicate entry"},
		{errors.Timeout(""), codes.DeadlineExceeded, "request timed out"},
		{errors.Canceled(""), codes.Canceled, "request canceled"},
		{errors.Unavailable(""), codes.Unavailable, "service unavailable"},
	}
	for _, c := range cases {
		t.Run(c.err.Code().String(), func(t *testing.T) {
			i := interceptor.ErrorUnaryServer()
			_, err := i(context.Background(), nil, nil, unaryHandler(c.err))
			assertStatus(t, err, c.wantCode, c.wantMsg)
		})
	}
}

func TestErrorUnaryInterceptor_PlainErrorBecomesInternal(t *testing.T) {
	i := interceptor.ErrorUnaryServer()
	_, err := i(context.Background(), nil, nil, unaryHandler(stderrors.New("db exploded")))
	assertStatus(t, err, codes.Internal, "internal server error")
}

func TestErrorUnaryInterceptor_ExistingStatusPassesThrough(t *testing.T) {
	original := status.Error(codes.PermissionDenied, "custom grpc message")
	i := interceptor.ErrorUnaryServer()
	_, err := i(context.Background(), nil, nil, unaryHandler(original))
	assertStatus(t, err, codes.PermissionDenied, "custom grpc message")
}

func TestErrorUnaryInterceptor_WrappedErrorHidesInternalDetail(t *testing.T) {
	cause := stderrors.New("select * from guests: connection refused to 10.0.0.5")
	err := errors.Wrap(cause, errors.CodeInternal, "could not load guests")

	i := interceptor.ErrorUnaryServer()
	_, got := i(context.Background(), nil, nil, unaryHandler(err))

	assertStatus(t, got, codes.Internal, "could not load guests")

	st, _ := status.FromError(got)
	if contains(st.Message(), "10.0.0.5") || contains(st.Message(), "connection refused") {
		t.Errorf("gRPC message leaked internal detail: %q", st.Message())
	}
}

// --- stream ------------------------------------------------------------------

type fakeStream struct{ grpc.ServerStream }

func TestErrorStreamInterceptor_NilError(t *testing.T) {
	i := interceptor.ErrorStreamServer()
	err := i(nil, fakeStream{}, nil, func(_ any, _ grpc.ServerStream) error { return nil })
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestErrorStreamInterceptor_ConvertsCustomError(t *testing.T) {
	i := interceptor.ErrorStreamServer()
	err := i(nil, fakeStream{}, nil, func(_ any, _ grpc.ServerStream) error {
		return errors.NotFound("event not found")
	})
	assertStatus(t, err, codes.NotFound, "event not found")
}

func TestErrorStreamInterceptor_ExistingStatusPassesThrough(t *testing.T) {
	original := status.Error(codes.Unavailable, "overloaded")
	i := interceptor.ErrorStreamServer()
	err := i(nil, fakeStream{}, nil, func(_ any, _ grpc.ServerStream) error { return original })
	assertStatus(t, err, codes.Unavailable, "overloaded")
}

// --- helpers -----------------------------------------------------------------

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
