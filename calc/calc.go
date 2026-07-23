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

// Mul returns the product of a and b.
func Mul(a, b int) int {
	return a * b
}

// Neg returns the negation of v.
func Neg(v int) int {
	return -v
}
