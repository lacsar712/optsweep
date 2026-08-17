package opts_test

import (
	"testing"
	"example.com/optsweep/internal/opts"
)

func TestNilOptions(t *testing.T) {
	if got := opts.LimitOr(nil, 7); got != 7 {
		t.Fatalf("got %d", got)
	}
}
