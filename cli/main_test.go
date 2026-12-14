package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestRunExitStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{nil, 0},
		{fmt.Errorf("interrupted: %w", context.Canceled), 130},
		{context.DeadlineExceeded, 1},
		{errors.Join(context.Canceled, errors.New("cleanup failed")), 1},
		{errors.New("runtime failure"), 1},
	} {
		if got := runExitStatus(tc.err); got != tc.want {
			t.Fatalf("status for %v = %d, want %d", tc.err, got, tc.want)
		}
	}
}
