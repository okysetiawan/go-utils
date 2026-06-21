package errors

import (
	stderrors "errors"
	"strings"
	"sync"
)

// MultiError accumulates multiple errors under a single message. Use
// NewMultiError to construct one, Append to collect errors, and ToErr to
// convert to a plain error (returning nil when no errors were appended).
//
// By default a MultiError does no locking and is not safe for concurrent use.
// When collecting errors from multiple goroutines, construct it with WithMutex
// (or WithLocker for a custom locker):
//
//	me := errors.NewMultiError("load failed", errors.WithMutex())
//	var wg sync.WaitGroup
//	for _, id := range ids {
//		wg.Add(1)
//		go func() { defer wg.Done(); me.Append(load(id)) }()
//	}
//	wg.Wait()
//	return me.ToErr()
type MultiError struct {
	msg  string
	mu   sync.Locker
	errs []error
}

// Option configures a MultiError at construction time.
type Option func(*MultiError)

// noopLocker is the default locker: it does nothing, so an unsynchronised
// MultiError pays no locking overhead.
type noopLocker struct{}

func (noopLocker) Lock()   {}
func (noopLocker) Unlock() {}

// WithLocker makes the MultiError safe for concurrent use with the given
// locker. A nil locker is ignored (the default no-op locker is kept).
func WithLocker(l sync.Locker) Option {
	return func(m *MultiError) {
		if l != nil {
			m.mu = l
		}
	}
}

// WithMutex is shorthand for WithLocker(&sync.Mutex{}).
func WithMutex() Option {
	return WithLocker(&sync.Mutex{})
}

// NewMultiError returns a new MultiError with the given summary message.
func NewMultiError(msg string, opts ...Option) *MultiError {
	m := &MultiError{msg: msg, mu: noopLocker{}}
	for _, o := range opts {
		o(m)
	}
	return m
}

// Append adds err to the collection. Nil errors are silently ignored.
// If err is itself a *MultiError its inner errors are flattened in.
func (m *MultiError) Append(err error) {
	if err == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var me *MultiError
	if stderrors.As(err, &me) {
		m.errs = append(m.errs, me.errs...)
		return
	}
	m.errs = append(m.errs, err)
}

// ToErr returns m as an error, or nil if no errors were appended.
// Assign the result rather than comparing m directly:
//
//	if err := me.ToErr(); err != nil { ... }
func (m *MultiError) ToErr() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.errs) == 0 {
		return nil
	}
	return m
}

// Error implements the error interface.
func (m *MultiError) Error() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var b strings.Builder
	b.WriteString(m.msg)
	for _, err := range m.errs {
		b.WriteString(":\n ")
		b.WriteString(err.Error())
	}
	return b.String()
}

// Unwrap returns the collected errors, enabling errors.Is and errors.As to
// traverse all of them (requires Go 1.20+).
func (m *MultiError) Unwrap() []error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.errs
}

// MultiToError is a convenience wrapper: if e is a *MultiError it calls
// ToErr (returning nil when empty), otherwise it returns e unchanged.
func MultiToError(e error) error {
	var me *MultiError
	if stderrors.As(e, &me) {
		return me.ToErr()
	}
	return e
}
