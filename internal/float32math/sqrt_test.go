package float32math

import (
	"math"
	"testing"

	"github.com/chewxy/math32"
)

// TestSqrtMatchesMath32 compares the results bit by bit with math32.Sqrt
// for special values and for samples spread over all float32 bit patterns.
func TestSqrtMatchesMath32(t *testing.T) {
	check := func(x float32) {
		got, want := Sqrt(x), math32.Sqrt(x)
		if math32.IsNaN(got) && math32.IsNaN(want) {
			return
		}
		if math.Float32bits(got) != math.Float32bits(want) {
			t.Errorf("Sqrt(%g) = %g, want %g", x, got, want)
		}
	}

	for _, x := range []float32{
		0, math32.Copysign(0, -1), 1, -1, 2, 4,
		math.SmallestNonzeroFloat32, math.MaxFloat32,
		math32.Inf(1), math32.Inf(-1), math32.NaN(),
	} {
		check(x)
	}

	// The odd step visits different mantissas for every exponent.
	const step = 4099
	for bits := uint64(0); bits <= math.MaxUint32; bits += step {
		check(math.Float32frombits(uint32(bits)))
	}
}
