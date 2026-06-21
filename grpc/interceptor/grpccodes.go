package interceptor

import (
	"github.com/okysetiawan/go-utils/errors"
	"google.golang.org/grpc/codes"
)

// GRPCCodeOf returns the gRPC status code for any error, using the same
// classification logic as errors.CodeOf.
func GRPCCodeOf(err error) codes.Code {
	return grpcCode(errors.CodeOf(err))
}

func grpcCode(c errors.Code) codes.Code {
	switch c {
	case errors.CodeBadRequest:
		return codes.InvalidArgument
	case errors.CodeUnauthorized:
		return codes.Unauthenticated
	case errors.CodeForbidden:
		return codes.PermissionDenied
	case errors.CodeNotFound:
		return codes.NotFound
	case errors.CodeConflict:
		return codes.AlreadyExists
	case errors.CodeTimeout:
		return codes.DeadlineExceeded
	case errors.CodeCanceled:
		return codes.Canceled
	case errors.CodeUnavailable:
		return codes.Unavailable
	case errors.CodeInternal:
		return codes.Internal
	default:
		return codes.Unknown
	}
}
