package errors_test

import (
	stderrors "errors"
	"sync"
	"testing"

	"github.com/okysetiawan/go-utils/errors"
)

func TestMultiError_ToErrNilWhenEmpty(t *testing.T) {
	me := errors.NewMultiError("op")
	if err := me.ToErr(); err != nil {
		t.Errorf("ToErr() on empty = %v, want nil", err)
	}
}

func TestMultiError_ToErrNonNilWhenPopulated(t *testing.T) {
	me := errors.NewMultiError("op")
	me.Append(errors.NotFound("x"))
	if err := me.ToErr(); err == nil {
		t.Error("ToErr() = nil, want non-nil")
	}
}

func TestMultiError_AppendIgnoresNil(t *testing.T) {
	me := errors.NewMultiError("op")
	me.Append(nil)
	if err := me.ToErr(); err != nil {
		t.Errorf("Append(nil) should keep multi empty, got %v", err)
	}
}

func TestMultiError_ErrorMessage(t *testing.T) {
	me := errors.NewMultiError("validation failed")
	me.Append(errors.BadRequest("name is required"))
	me.Append(errors.BadRequest("email is required"))

	got := me.Error()
	if !contains(got, "validation failed") {
		t.Errorf("Error() = %q, want summary message", got)
	}
	if !contains(got, "name is required") || !contains(got, "email is required") {
		t.Errorf("Error() = %q, want all individual messages", got)
	}
}

func TestMultiError_FlattenNestedMultiError(t *testing.T) {
	inner := errors.NewMultiError("inner")
	inner.Append(errors.NotFound("a"))
	inner.Append(errors.NotFound("b"))

	outer := errors.NewMultiError("outer")
	outer.Append(inner)

	if len(outer.Unwrap()) != 2 {
		t.Errorf("expected flattened 2 errors, got %d", len(outer.Unwrap()))
	}
}

func TestMultiError_ConcurrentAppendWithMutex(t *testing.T) {
	me := errors.NewMultiError("concurrent", errors.WithMutex())

	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			me.Append(errors.Internal("boom"))
		}()
	}
	wg.Wait()

	if got := len(me.Unwrap()); got != n {
		t.Errorf("Unwrap() len = %d, want %d", got, n)
	}
}

func TestMultiError_UnwrapEnablesErrorsIs(t *testing.T) {
	target := errors.NotFound("guest not found")
	me := errors.NewMultiError("op")
	me.Append(errors.BadRequest("bad"))
	me.Append(target)

	if !stderrors.Is(me, errors.NotFound("")) {
		t.Error("errors.Is through MultiError = false, want true")
	}
}

func TestMultiToError_NilOnEmpty(t *testing.T) {
	me := errors.NewMultiError("op")
	if err := errors.MultiToError(me); err != nil {
		t.Errorf("MultiToError(empty) = %v, want nil", err)
	}
}

func TestMultiToError_PassThroughNonMulti(t *testing.T) {
	plain := stderrors.New("plain")
	if got := errors.MultiToError(plain); got != plain {
		t.Errorf("MultiToError(plain) = %v, want same error", got)
	}
}
