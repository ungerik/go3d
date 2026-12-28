// Package float32math contains float32 math functions
// that are faster than their github.com/chewxy/math32 counterparts.
package float32math

import "math"

// Sqrt returns the square root of x.
//
// The compiler inlines it and replaces the float64 round trip
// with a single float32 square root instruction where the CPU has one,
// while math32.Sqrt calls an assembly function that can't be inlined,
// or a slower pure Go version.
// The result is correctly rounded also without that instruction,
// because float64 has more than twice the precision of float32.
func Sqrt(x float32) float32 {
	return float32(math.Sqrt(float64(x)))
}
