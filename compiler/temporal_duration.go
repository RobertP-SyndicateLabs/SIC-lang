package compiler

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var errNegativeDuration = errors.New("duration must be >= 0")
var errDurationNotNumeric = errors.New("duration must be numeric")

// Both manuscript adapters produce the same nonnegative host duration.
func exactTemporalDuration(value sicInteger, unit string) (time.Duration, error) {
	var scale int64
	switch unit {
	case "NANOSECOND":
		scale = int64(time.Nanosecond)
	case "MICROSECOND":
		scale = int64(time.Microsecond)
	case "MILLISECOND":
		scale = int64(time.Millisecond)
	case "SECOND":
		scale = int64(time.Second)
	case "MINUTE":
		scale = int64(time.Minute)
	case "HOUR":
		scale = int64(time.Hour)
	default:
		return 0, fmt.Errorf("invalid temporal unit")
	}
	if value.sign() < 0 {
		return 0, errNegativeDuration
	}
	if value.large != nil || value.small > math.MaxInt64/scale {
		return 0, fmt.Errorf("duration outside representable range")
	}
	return time.Duration(value.small * scale), nil
}

func historicalTemporalDuration(value exprValue) (time.Duration, error) {
	if value.kind == exprInt {
		return exactTemporalDuration(value.i, "SECOND")
	}
	seconds, ok := value.asFloat()
	if !ok {
		return 0, errDurationNotNumeric
	}
	if seconds < 0 {
		return 0, errNegativeDuration
	}
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0, fmt.Errorf("invalid historical duration")
	}
	nanoseconds := seconds * float64(time.Second)
	// The exclusive bound is exactly representable as float64.
	if nanoseconds >= 9223372036854775808.0 {
		return 0, fmt.Errorf("duration outside representable range")
	}
	return time.Duration(nanoseconds), nil
}
