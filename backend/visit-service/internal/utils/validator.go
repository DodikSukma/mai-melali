// Package utils provides validation helpers for the Visit Service.
package utils

// Clamp returns n clamped to the inclusive range [min, max].
func Clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

// DefaultInt returns val if val > 0, otherwise returns defaultVal.
func DefaultInt(val, defaultVal int) int {
	if val > 0 {
		return val
	}
	return defaultVal
}
