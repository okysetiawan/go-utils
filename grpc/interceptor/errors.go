// Package interceptor provides gRPC server interceptors that convert
// *errors.Error values into proper gRPC status errors so that callers receive
// the right gRPC code and a safe public message.
package interceptor

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/okysetiawan/go-utils/errors"
)

// ErrorUnaryInterceptor returns a unary server interceptor that converts any
// *errors.Error returned by the handler into a gRPC status error. Errors that
// are already gRPC status errors are passed through unchanged.
func ErrorUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		return resp, convert(err)
	}
}

// ErrorStreamInterceptor returns a stream server interceptor that converts any
// *errors.Error returned by the handler into a gRPC status error. Errors that
// are already gRPC status errors are passed through unchanged.
func ErrorStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return convert(handler(srv, ss))
	}
}

// convert turns err into a gRPC status error using the code and public message
// resolved from the errors package. Already-status errors pass through so that
// handlers which explicitly construct a status.Error are not overwritten.
func convert(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return status.Error(errors.GRPCCodeOf(err), errors.MessageOf(err))
}
