package langext

import (
	"os"
)

type IntegerConstraint interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type NumberConstraint interface {
	IntegerConstraint | ~float32 | ~float64
}

func Ptr[T any](v T) *T {
	return &v
}

func Coalesce[T any](v1 *T, def T) T {
	if v1 != nil {
		return *v1
	}

	return def
}

func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
