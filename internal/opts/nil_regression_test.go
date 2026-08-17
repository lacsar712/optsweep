package opts_test

import (
	"testing"

	"example.com/optsweep/internal/opts"
)

// TestLimitOrNilRegression guards against the nil-pointer dereference that
// occurred when LimitOr was called with a nil *Options.
func TestLimitOrNilRegression(t *testing.T) {
	if got := opts.LimitOr(nil, 7); got != 7 {
		t.Fatalf("nil Options: got %d, want 7", got)
	}
}

// TestLimitOrZeroValue ensures a non-nil but unset Options still falls back to def.
func TestLimitOrZeroValue(t *testing.T) {
	o := &opts.Options{Limit: 0}
	if got := opts.LimitOr(o, 7); got != 7 {
		t.Fatalf("zero Limit: got %d, want 7", got)
	}
}

// TestLimitOrSet ensures a set Limit is returned as-is.
func TestLimitOrSet(t *testing.T) {
	o := &opts.Options{Limit: 42}
	if got := opts.LimitOr(o, 7); got != 42 {
		t.Fatalf("set Limit: got %d, want 42", got)
	}
}
