package vec4

import (
	"testing"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/vec3"
)

func TestIsZeroEps(t *testing.T) {
	tests := []struct {
		name    string
		vec     T
		epsilon float32
		want    bool
	}{
		{"exact zero", T{0, 0, 0, 0}, 0.0001, true},
		{"within epsilon", T{0.00001, -0.00001, 0.00001, -0.00001}, 0.0001, true},
		{"at epsilon boundary", T{0.0001, 0.0001, 0.0001, 0.0001}, 0.0001, true},
		{"outside epsilon", T{0.001, 0, 0, 0}, 0.0001, false},
		{"one component outside", T{0.00001, 0.001, 0.00001, 0.00001}, 0.0001, false},
		{"negative outside epsilon", T{-0.001, 0, 0, 0}, 0.0001, false},
		{"large values", T{1.0, 2.0, 3.0, 4.0}, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vec.IsZeroEps(tt.epsilon); got != tt.want {
				t.Errorf("IsZeroEps() = %v, want %v for vec %v with epsilon %v", got, tt.want, tt.vec, tt.epsilon)
			}
		})
	}
}

func TestMethodAddSub(t *testing.T) {
	// Different W: receiver is divided by W before adding/subtracting.
	a := T{4, 0, 0, 2}
	b := T{1, 0, 0, 1}
	if ptr := a.Add(&b); ptr != &a {
		t.Errorf("(*T).Add() did not return receiver pointer")
	}
	if want := (T{3, 0, 0, 1}); a != want {
		t.Errorf("Add with different W = %v, want %v", a, want)
	}

	a = T{4, 0, 0, 2}
	if ptr := a.Sub(&b); ptr != &a {
		t.Errorf("(*T).Sub() did not return receiver pointer")
	}
	if want := (T{1, 0, 0, 1}); a != want {
		t.Errorf("Sub with different W = %v, want %v", a, want)
	}

	// Equal W != 1: XYZ are added/subtracted directly while preserving W.
	c := T{2, 4, 6, 2}
	d := T{2, 2, 2, 2}
	c.Add(&d)
	if want := (T{4, 6, 8, 2}); c != want {
		t.Errorf("Add with equal W!=1 = %v, want %v", c, want)
	}

	c = T{6, 4, 2, 2}
	c.Sub(&d)
	if want := (T{4, 2, 0, 2}); c != want {
		t.Errorf("Sub with equal W!=1 = %v, want %v", c, want)
	}
}

func TestFuncAddSub(t *testing.T) {
	// Equal W != 1: {2,0,0,2} + {2,0,0,2} = {4,0,0,2} representing (2,0,0).
	a := T{2, 0, 0, 2}
	b := T{2, 0, 0, 2}
	if got, want := Add(&a, &b), (T{4, 0, 0, 2}); got != want {
		t.Errorf("Add(equal W!=1) = %v, want %v", got, want)
	}
	if got, want := Sub(&a, &b), (T{0, 0, 0, 2}); got != want {
		t.Errorf("Sub(equal W!=1) = %v, want %v", got, want)
	}

	// Different W: normalize both by W and produce W = 1.
	c := T{4, 0, 0, 2}
	d := T{1, 0, 0, 1}
	if got, want := Add(&c, &d), (T{3, 0, 0, 1}); got != want {
		t.Errorf("Add(different W) = %v, want %v", got, want)
	}
	if got, want := Sub(&c, &d), (T{1, 0, 0, 1}); got != want {
		t.Errorf("Sub(different W) = %v, want %v", got, want)
	}
	if c != (T{4, 0, 0, 2}) || d != (T{1, 0, 0, 1}) {
		t.Errorf("package Add/Sub mutated input vectors")
	}
}

func TestAngle(t *testing.T) {
	const eps = 1e-6

	tests := []struct {
		name string
		a, b T
		want float32
	}{
		{"parallel", T{1, 0, 0, 1}, T{2, 0, 0, 1}, 0},
		{"anti-parallel", T{1, 0, 0, 1}, T{-1, 0, 0, 1}, math.Pi},
		{"orthogonal", T{1, 0, 0, 1}, T{0, 1, 0, 1}, math.Pi / 2},
		{"near-1 FP overshoot >1", T{1, 1, 1, 1}, T{1, 1, 1, 1}, 0},
		{"near-1 FP overshoot parallel", T{1, 2, 3, 1}, T{1, 2, 3, 1}, 0},
		{"near-1 FP overshoot scaled", T{0.1, 0.2, 0.3, 1}, T{0.1, 0.2, 0.3, 1}, 0},
		{"near-1 FP overshoot anti-parallel", T{1, 2, 3, 1}, T{-1, -2, -3, 1}, math.Pi},
		{"different W parallel", T{2, 0, 0, 2}, T{3, 0, 0, 3}, 0},
		{"different W orthogonal", T{2, 0, 0, 2}, T{0, 4, 0, 4}, math.Pi / 2},
		{"zero first", T{0, 0, 0, 1}, T{1, 0, 0, 1}, 0},
		{"zero second", T{1, 0, 0, 1}, T{0, 0, 0, 1}, 0},
		{"both zero", T{0, 0, 0, 1}, T{0, 0, 0, 1}, 0},
		{"length overflow parallel", T{1e20, 0, 0, 1}, T{1e20, 0, 0, 1}, 0},
		{"length overflow", T{1e20, 0, 0, 1}, T{1e20, 1e20, 0, 1}, math.Pi / 4},
		{"length overflow and short", T{1e20, 0, 0, 1}, T{1e-20, 1e-20, 0, 1}, math.Pi / 4},
		{"both short", T{1e-20, 0, 0, 1}, T{1e-20, 1e-20, 0, 1}, math.Pi / 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Angle(&tt.a, &tt.b)
			if math.IsNaN(got) {
				t.Fatalf("Angle(%v, %v) = NaN, want %v", tt.a, tt.b, tt.want)
			}
			if math.Abs(got-tt.want) > eps {
				t.Errorf("Angle(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestDotAndDot4(t *testing.T) {
	a := T{2, 4, 6, 2} // homogeneous (1, 2, 3)
	b := T{3, 6, 9, 3} // homogeneous (1, 2, 3)

	if got := Dot(&a, &b); math.Abs(got-14) > 1e-6 {
		t.Errorf("Dot(%v, %v) = %v, want 14", a, b, got)
	}
	if got := Dot4(&a, &b); got != 90 {
		t.Errorf("Dot4(%v, %v) = %v, want 90", a, b, got)
	}

	// Orthogonal 3D points with W=1 have Dot=0 but Dot4=1.
	if got := Dot(&UnitXW, &UnitYW); got != 0 {
		t.Errorf("Dot(UnitXW, UnitYW) = %v, want 0", got)
	}
	if got := Dot4(&UnitXW, &UnitYW); got != 1 {
		t.Errorf("Dot4(UnitXW, UnitYW) = %v, want 1", got)
	}
}

func TestCross(t *testing.T) {
	if got := Cross(&UnitXW, &UnitYW); got != UnitZW {
		t.Errorf("Cross(UnitXW, UnitYW) = %v, want %v", got, UnitZW)
	}
	if got := Cross(&UnitYW, &UnitZW); got != UnitXW {
		t.Errorf("Cross(UnitYW, UnitZW) = %v, want %v", got, UnitXW)
	}
	if got := Cross(&UnitZW, &UnitXW); got != UnitYW {
		t.Errorf("Cross(UnitZW, UnitXW) = %v, want %v", got, UnitYW)
	}

	// Homogeneous scaling by W is divided out before crossing.
	a := T{2, 0, 0, 2}
	b := T{0, 3, 0, 3}
	if got := Cross(&a, &b); got != UnitZW {
		t.Errorf("Cross(%v, %v) = %v, want %v", a, b, got, UnitZW)
	}
	if got, want := Cross(&b, &a), (T{0, 0, -1, 1}); got != want {
		t.Errorf("Cross(%v, %v) = %v, want %v", b, a, got, want)
	}
}

func TestDivideByW(t *testing.T) {
	orig := T{2, 4, 6, 2}

	if got, want := orig.Vec3DividedByW(), (vec3.T{1, 2, 3}); got != want {
		t.Errorf("Vec3DividedByW() = %v, want %v", got, want)
	}
	if got, want := orig.DividedByW(), (T{1, 2, 3, 1}); got != want {
		t.Errorf("DividedByW() = %v, want %v", got, want)
	}
	if orig != (T{2, 4, 6, 2}) {
		t.Errorf("DividedByW() mutated receiver")
	}

	v := orig
	if ptr := v.DivideByW(); ptr != &v {
		t.Errorf("DivideByW() did not return receiver pointer")
	}
	if want := (T{1, 2, 3, 1}); v != want {
		t.Errorf("DivideByW() = %v, want %v", v, want)
	}
}

func TestLengthAndNormalize(t *testing.T) {
	const eps = 1e-6

	// Homogeneous {6, 8, 0, 2} represents (3, 4, 0) with length 5.
	v := T{6, 8, 0, 2}
	if got := v.LengthSqr(); math.Abs(got-25) > eps {
		t.Errorf("%v.LengthSqr() = %v, want 25", v, got)
	}
	if got := v.Length(); math.Abs(got-5) > eps {
		t.Errorf("%v.Length() = %v, want 5", v, got)
	}

	normCopy := v.Normalized()
	if v != (T{6, 8, 0, 2}) {
		t.Errorf("Normalized() mutated receiver")
	}
	want := T{0.6, 0.8, 0, 1}
	for i := range want {
		if math.Abs(normCopy[i]-want[i]) > eps {
			t.Errorf("Normalized() = %v, want %v", normCopy, want)
			break
		}
	}

	if ptr := v.Normalize(); ptr != &v {
		t.Errorf("Normalize() did not return receiver pointer")
	}
	for i := range want {
		if math.Abs(v[i]-want[i]) > eps {
			t.Errorf("Normalize() = %v, want %v", v, want)
			break
		}
	}
}

func TestShuffle(t *testing.T) {
	v := T{1, 2, 3, 4}

	if got, want := v.Shuffled(WZYX), (T{4, 3, 2, 1}); got != want {
		t.Errorf("Shuffled(WZYX) = %v, want %v", got, want)
	}
	if got, want := v.Shuffled(XXXX), (T{1, 1, 1, 1}); got != want {
		t.Errorf("Shuffled(XXXX) = %v, want %v", got, want)
	}
	if got, want := v.Shuffled(BGRA), (T{3, 2, 1, 4}); got != want {
		t.Errorf("Shuffled(BGRA) = %v, want %v", got, want)
	}
	if v != (T{1, 2, 3, 4}) {
		t.Errorf("Shuffled() mutated receiver")
	}

	if ptr := v.Shuffle(WZYX); ptr != &v {
		t.Errorf("Shuffle() did not return receiver pointer")
	}
	if want := (T{4, 3, 2, 1}); v != want {
		t.Errorf("Shuffle(WZYX) = %v, want %v", v, want)
	}
}

// TestAngleSmallAndNearPi checks angles that can't be calculated
// from the cosine, because it rounds to 1 or -1.
func TestAngleSmallAndNearPi(t *testing.T) {
	// The negated comparisons also fail for NaN
	const eps = 1e-6
	for angle := float32(0.1); angle > 1e-7; angle /= 10 {
		sin, cos := math.Sin(angle), math.Cos(angle)
		for _, length := range []float32{0.01, 1, 1000} {
			a := T{length, 0, 0, 1}
			b := T{cos, sin, 0, 1}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{cos, -sin, 0, 1}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{-cos, sin, 0, 1}
			if got := Angle(&a, &b); !(math.Abs(got-(math.Pi-angle)) <= eps) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, math.Pi-angle)
			}
		}
		// The products of the cross product don't cancel exactly for vectors
		// that are not on an axis, so only the absolute error is small.
		a := T{0.36, 0.48, 0.8, 1}
		b := T{0.36*cos - 0.8*sin, 0.48*cos + 0.6*sin, 0.8 * cos, 1}
		if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps) {
			t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
		}
	}
}
