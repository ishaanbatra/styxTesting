package calc

import (
	"math"
	"strconv"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"positives", 2, 3, 5},
		{"negative", -4, 1, -3},
		{"zero", 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Add(tt.a, tt.b); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name      string
		v, lo, hi int
		want      int
	}{
		{"below", -5, 0, 10, 0},
		{"inside", 5, 0, 10, 5},
		{"above", 15, 0, 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clamp(tt.v, tt.lo, tt.hi); got != tt.want {
				t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tt.v, tt.lo, tt.hi, got, tt.want)
			}
		})
	}
}

func TestSquare(t *testing.T) {
	maxSquareRoot := 46340           // floor(sqrt(math.MaxInt32))
	firstOverflowWant := -2147479015 // 46341^2 reduced modulo 2^32.
	if strconv.IntSize == 64 {
		maxSquareRoot64 := int64(3037000499)               // floor(sqrt(math.MaxInt64))
		firstOverflowWant64 := int64(-9223372036709301616) // 3037000500^2 reduced modulo 2^64.
		maxSquareRoot = int(maxSquareRoot64)
		firstOverflowWant = int(firstOverflowWant64)
	}
	firstOverflowingRoot := maxSquareRoot + 1

	tests := []struct {
		name string
		v    int
		want int
	}{
		{"positive", 3, 9},
		{"negative", -4, 16},
		{"zero", 0, 0},
		{"largest safe positive", maxSquareRoot, maxSquareRoot * maxSquareRoot},
		{"largest safe negative", -maxSquareRoot, maxSquareRoot * maxSquareRoot},
		{
			"first overflowing positive",
			firstOverflowingRoot,
			firstOverflowWant,
		},
		{
			"first overflowing negative",
			-firstOverflowingRoot,
			firstOverflowWant,
		},
		{"max int wraps", math.MaxInt, 1}, // (2^(n-1) - 1)^2 mod 2^n = 1.
		{"min int wraps", math.MinInt, 0}, // (-2^(n-1))^2 mod 2^n = 0.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Square(tt.v); got != tt.want {
				t.Errorf("Square(%d) = %d, want %d", tt.v, got, tt.want)
			}
		})
	}
}
