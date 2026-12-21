package timeext

import (
	"ffsyncclient/goext/langext"
	"math"
	"time"
)

func FromSeconds[T langext.NumberConstraint](v T) time.Duration {
	return time.Duration(int64(float64(v) * float64(time.Second)))
}

func UnixFloatSeconds(v float64) time.Time {
	sec, dec := math.Modf(v)
	return time.Unix(int64(sec), int64(dec*(1e9)))
}

func Min(a time.Time, b time.Time) time.Time {
	if a.UnixNano() < b.UnixNano() {
		return a
	} else {
		return b
	}
}
