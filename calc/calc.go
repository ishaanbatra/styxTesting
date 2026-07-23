// Package calc is a deliberately tiny package that gives styx e2e pipeline
// runs something real to build, test, and modify.
package calc

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Clamp bounds v to the inclusive range [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Square returns the square of v using Go's int arithmetic.
// If the mathematical result is not representable as an int, it wraps according
// to Go's signed integer overflow semantics.
func Square(v int) int {
	return v * v
}
