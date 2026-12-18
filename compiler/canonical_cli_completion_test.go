package compiler

import (
	"context"
	"errors"
	"testing"
)

func TestCanonicalCLICompletion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		service *CanonicalAltarService
		host    error
		result  error
		want    error
	}{
		{"batch", nil, context.Canceled, context.Canceled, context.Canceled},
		{"activated", &CanonicalAltarService{}, context.Canceled, context.Canceled, context.Canceled},
		{"sustained", &CanonicalAltarService{sustainInterrupted: true}, context.Canceled, context.Canceled, nil},
		{"deadline", &CanonicalAltarService{sustainInterrupted: true}, context.DeadlineExceeded, context.DeadlineExceeded, context.DeadlineExceeded},
		{"normal", nil, nil, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := canonicalCLICompletion(tc.host, tc.service, tc.result); !errors.Is(got, tc.want) {
				t.Fatalf("completion = %v, want %v", got, tc.want)
			}
		})
	}
}
