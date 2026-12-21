//go:build !windows

package termext

func enableColor() bool {
	return true
}
