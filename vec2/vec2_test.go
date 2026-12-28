package vec2

import (
	"strconv"
	"testing"

	math64 "math"

	math "github.com/chewxy/math32"
)

func TestAbs(t *testing.T) {
	v1 := T{1.5, -2.6}

	expectedV1 := T{1.5, 2.6}
	expectedV2 := T{1.5, 2.6}

	v2 := v1.Abs()

	if v1 != expectedV1 {
		t.Fail()
	}
	if *v2 != expectedV2 {
		t.Fail()
	}
}

func TestAbsed(t *testing.T) {
	v1 := T{1.5, -2.6}

	expectedV1 := T{1.5, -2.6}
	expectedV2 := T{1.5, 2.6}

	v2 := v1.Absed()

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
}

func TestNormal(t *testing.T) {
	v1 := T{1.0, 1.0}

	v1Length := math.Sqrt(1*1 + 1*1)
	expectedV1n := T{float32(1 / v1Length), float32(-1 / v1Length)}

	v1n := v1.Normal()

	if v1n != expectedV1n {
		t.Fail()
	}
}

func TestNormal2(t *testing.T) {
	v1 := T{4, 6}

	v1Length := math.Sqrt(4*4 + 6*6)
	expectedV1n := T{float32(6.0 / v1Length), float32(-4 / v1Length)}

	v1n := v1.Normal()

	if v1n != expectedV1n {
		t.Fail()
	}
}

func TestNormalCCW(t *testing.T) {
	v1 := T{1.0, 1.0}

	v1Length := math.Sqrt(1*1 + 1*1)
	expectedV1n := T{float32(-1 / v1Length), float32(1 / v1Length)}

	v1n := v1.NormalCCW()

	if v1n != expectedV1n {
		t.Fail()
	}
}

func TestNormalCCW2(t *testing.T) {
	v1 := T{4, 6}

	v1Length := math.Sqrt(4*4 + 6*6)
	expectedV1n := T{float32(-6.0 / v1Length), float32(4 / v1Length)}

	v1n := v1.NormalCCW()

	if v1n != expectedV1n {
		t.Fail()
	}
}

func TestAdd(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{10, 10}
	expectedV2 := T{9, 8}
	expectedV3 := T{10, 10}

	v3 := v1.Add(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if *v3 != expectedV3 {
		t.Fail()
	}
}

func TestAdded(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{1, 2}
	expectedV2 := T{9, 8}
	expectedV3 := T{10, 10}

	v3 := v1.Added(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if v3 != expectedV3 {
		t.Fail()
	}
}

func TestSub(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{-8, -6}
	expectedV2 := T{9, 8}
	expectedV3 := T{-8, -6}

	v3 := v1.Sub(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if *v3 != expectedV3 {
		t.Fail()
	}
}

func TestSubed(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{1, 2}
	expectedV2 := T{9, 8}
	expectedV3 := T{-8, -6}

	v3 := v1.Subed(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if v3 != expectedV3 {
		t.Fail()
	}
}

func TestMul(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{9, 16}
	expectedV2 := T{9, 8}
	expectedV3 := T{9, 16}

	v3 := v1.Mul(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if *v3 != expectedV3 {
		t.Fail()
	}
}

func TestMuled(t *testing.T) {
	v1 := T{1, 2}
	v2 := T{9, 8}

	expectedV1 := T{1, 2}
	expectedV2 := T{9, 8}
	expectedV3 := T{9, 16}

	v3 := v1.Muled(&v2)

	if v1 != expectedV1 {
		t.Fail()
	}
	if v2 != expectedV2 {
		t.Fail()
	}
	if v3 != expectedV3 {
		t.Fail()
	}
}

func TestAngle(t *testing.T) {
	radFor45deg := float32(math.Pi / 4.0)
	testSetups := []struct {
		a, b          T
		expectedAngle float32
		name          string
	}{
		{a: T{1, 0}, b: T{1, 0}, expectedAngle: 0 * radFor45deg, name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0}, b: T{1, 1}, expectedAngle: 1 * radFor45deg, name: "45 degree angle"},
		{a: T{1, 0}, b: T{0, 1}, expectedAngle: 2 * radFor45deg, name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{-1, 1}, expectedAngle: 3 * radFor45deg, name: "135 degree angle"},
		{a: T{1, 0}, b: T{-1, 0}, expectedAngle: 4 * radFor45deg, name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0}, b: T{-1, -1}, expectedAngle: (8 - 5) * radFor45deg, name: "225 degree angle"},
		{a: T{1, 0}, b: T{0, -1}, expectedAngle: (8 - 6) * radFor45deg, name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{1, -1}, expectedAngle: (8 - 7) * radFor45deg, name: "315 degree angle"},
	}

	for _, testSetup := range testSetups {
		t.Run(testSetup.name, func(t *testing.T) {
			angle := Angle(&testSetup.a, &testSetup.b)

			if !PracticallyEquals(angle, testSetup.expectedAngle, 0.00000001) {
				t.Errorf("Angle expected to be %f but was %f for test \"%s\".", testSetup.expectedAngle, angle, testSetup.name)
			}
		})
	}
}

func TestCosine(t *testing.T) {
	radFor45deg := float32(math.Pi / 4.0)
	testSetups := []struct {
		a, b           T
		expectedCosine float32
		name           string
	}{
		{a: T{1, 0}, b: T{1, 0}, expectedCosine: math.Cos(0 * radFor45deg), name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0}, b: T{1, 1}, expectedCosine: math.Cos(1 * radFor45deg), name: "45 degree angle"},
		{a: T{1, 0}, b: T{0, 1}, expectedCosine: math.Cos(2 * radFor45deg), name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{-1, 1}, expectedCosine: math.Cos(3 * radFor45deg), name: "135 degree angle"},
		{a: T{1, 0}, b: T{-1, 0}, expectedCosine: math.Cos(4 * radFor45deg), name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0}, b: T{-1, -1}, expectedCosine: math.Cos(5 * radFor45deg), name: "225 degree angle"},
		{a: T{1, 0}, b: T{0, -1}, expectedCosine: math.Cos(6 * radFor45deg), name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{1, -1}, expectedCosine: math.Cos(7 * radFor45deg), name: "315 degree angle"},
	}

	for _, testSetup := range testSetups {
		t.Run(testSetup.name, func(t *testing.T) {
			cos := Cosine(&testSetup.a, &testSetup.b)

			if !PracticallyEquals(cos, testSetup.expectedCosine, 0.000001) {
				t.Errorf("Cosine expected to be %f but was %f for test \"%s\".", testSetup.expectedCosine, cos, testSetup.name)
			}
		})
	}
}

func TestSinus(t *testing.T) {
	radFor45deg := float32(math.Pi / 4.0)
	testSetups := []struct {
		a, b         T
		expectedSine float32
		name         string
	}{
		{a: T{1, 0}, b: T{1, 0}, expectedSine: math.Sin(0 * radFor45deg), name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0}, b: T{1, 1}, expectedSine: math.Sin(1 * radFor45deg), name: "45 degree angle"},
		{a: T{1, 0}, b: T{0, 1}, expectedSine: math.Sin(2 * radFor45deg), name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{-1, 1}, expectedSine: math.Sin(3 * radFor45deg), name: "135 degree angle"},
		{a: T{1, 0}, b: T{-1, 0}, expectedSine: math.Sin(4 * radFor45deg), name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0}, b: T{-1, -1}, expectedSine: math.Sin(5 * radFor45deg), name: "225 degree angle"},
		{a: T{1, 0}, b: T{0, -1}, expectedSine: math.Sin(6 * radFor45deg), name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0}, b: T{1, -1}, expectedSine: math.Sin(7 * radFor45deg), name: "315 degree angle"},
	}

	for _, testSetup := range testSetups {
		t.Run(testSetup.name, func(t *testing.T) {
			sin := Sinus(&testSetup.a, &testSetup.b)

			if !PracticallyEquals(sin, testSetup.expectedSine, 0.000001) {
				t.Errorf("Sine expected to be %f but was %f for test \"%s\".", testSetup.expectedSine, sin, testSetup.name)
			}
		})
	}
}

func TestLeftRightWinding(t *testing.T) {
	a := T{1.0, 0.0}

	for angle := 0; angle <= 360; angle += 15 {
		rad := (math64.Pi / 180.0) * float64(angle)

		bx := float32(clampDecimals(math64.Cos(rad), 4))
		by := float32(clampDecimals(math64.Sin(rad), 4))
		b := T{bx, by}

		t.Run("left winding angle "+strconv.Itoa(angle), func(t *testing.T) {
			lw := IsLeftWinding(&a, &b)
			rw := IsRightWinding(&a, &b)

			if angle%180 == 0 {
				// No winding at 0, 180 and 360 degrees
				if lw || rw {
					t.Errorf("Neither left or right winding should be true on angle %d. Left winding=%t, right winding=%t", angle, lw, rw)
				}
			} else if angle < 180 {
				// Left winding at 0 < angle < 180
				if !lw || rw {
					t.Errorf("Left winding should be true (not right winding) on angle %d. Left winding=%t, right winding=%t", angle, lw, rw)
				}
			} else if angle > 180 {
				// Right winding at 180 < angle < 360
				if lw || !rw {
					t.Errorf("Right winding should be true (not left winding) on angle %d. Left winding=%t, right winding=%t", angle, lw, rw)
				}
			}
		})
	}
}

func clampDecimals(decimalValue float64, amountDecimals float64) float64 {
	factor := math64.Pow(10, amountDecimals)
	return math64.Round(decimalValue*factor) / factor
}

func TestIsZeroEps(t *testing.T) {
	tests := []struct {
		name    string
		vec     T
		epsilon float32
		want    bool
	}{
		{"exact zero", T{0, 0}, 0.0001, true},
		{"within epsilon", T{0.00001, -0.00001}, 0.0001, true},
		{"at epsilon boundary", T{0.0001, 0.0001}, 0.0001, true},
		{"outside epsilon", T{0.001, 0}, 0.0001, false},
		{"one component outside", T{0.00001, 0.001}, 0.0001, false},
		{"negative outside epsilon", T{-0.001, 0}, 0.0001, false},
		{"large values", T{1.0, 2.0}, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vec.IsZeroEps(tt.epsilon); got != tt.want {
				t.Errorf("IsZeroEps() = %v, want %v for vec %v with epsilon %v", got, tt.want, tt.vec, tt.epsilon)
			}
		})
	}
}

func TestNormalizeEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		vec         T
		checkLength bool
	}{
		{"zero vector", T{0, 0}, false},
		{"tiny vector (below epsilon)", T{1e-10, 1e-10}, false},
		{"already normalized", T{1, 0}, true},
		{"nearly normalized positive deviation", T{1.0000001, 0}, true},
		{"nearly normalized negative deviation", T{0.9999999, 0}, true},
		{"nearly normalized mixed", T{0.7071068, 0.7071067}, true}, // ~sqrt(2)/2 components
		{"needs normalization", T{3, 4}, true},
		{"negative components", T{-3, -4}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tt.vec
			originalLengthSqr := original.LengthSqr()
			result := tt.vec.Normalize()

			// Check that Normalize returns pointer to vec
			if result != &tt.vec {
				t.Errorf("Normalize() should return pointer to vec")
			}

			if tt.checkLength {
				length := tt.vec.Length()
				if !PracticallyEquals(length, 1.0, 0.001) {
					t.Errorf("After Normalize(), Length() = %v, want 1.0 (original lengthSqr=%v)", length, originalLengthSqr)
				}
			}
		})
	}
}

func TestNormalizedEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		vec         T
		checkLength bool
	}{
		{"zero vector", T{0, 0}, false},
		{"tiny vector", T{1e-10, 1e-10}, false},
		{"already normalized", T{1, 0}, true},
		{"needs normalization", T{3, 4}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tt.vec
			result := tt.vec.Normalized()

			// Check that original is unchanged
			if tt.vec != original {
				t.Errorf("Normalized() modified original vector")
			}

			if tt.checkLength {
				length := result.Length()
				if !PracticallyEquals(length, 1.0, 0.0001) {
					t.Errorf("Normalized().Length() = %v, want 1.0", length)
				}
			}
		})
	}
}

func TestRotate(t *testing.T) {
	const eps = 1e-6

	tests := []struct {
		name  string
		vec   T
		angle float32
		want  T
	}{
		{"UnitX +pi/2 -> UnitY", UnitX, math.Pi / 2, UnitY},
		{"UnitY +pi/2 -> -UnitX", UnitY, math.Pi / 2, T{-1, 0}},
		{"UnitX -pi/2 -> -UnitY", UnitX, -math.Pi / 2, T{0, -1}},
		{"UnitX +pi -> -UnitX", UnitX, math.Pi, T{-1, 0}},
		{"UnitX +2pi -> UnitX", UnitX, 2 * math.Pi, UnitX},
		{"UnitX +pi/4", UnitX, math.Pi / 4, T{math.Sqrt2 / 2, math.Sqrt2 / 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := tt.vec
			gotCopy := orig.Rotated(tt.angle)
			if orig != tt.vec {
				t.Errorf("Rotated() mutated receiver: got %v, want %v", orig, tt.vec)
			}
			if !gotCopy.PracticallyEquals(&tt.want, eps) {
				t.Errorf("Rotated(%v) = %v, want %v", tt.angle, gotCopy, tt.want)
			}

			v := tt.vec
			ptr := v.Rotate(tt.angle)
			if ptr != &v {
				t.Errorf("Rotate() did not return receiver pointer")
			}
			if !v.PracticallyEquals(&tt.want, eps) {
				t.Errorf("Rotate(%v) = %v, want %v", tt.angle, v, tt.want)
			}
		})
	}
}

func TestRotate90Deg(t *testing.T) {
	v := T{3, 4}
	if ptr := v.Rotate90DegLeft(); ptr != &v {
		t.Errorf("Rotate90DegLeft() did not return receiver pointer")
	}
	if v != (T{-4, 3}) {
		t.Errorf("Rotate90DegLeft() = %v, want {-4, 3}", v)
	}

	if ptr := v.Rotate90DegRight(); ptr != &v {
		t.Errorf("Rotate90DegRight() did not return receiver pointer")
	}
	if v != (T{3, 4}) {
		t.Errorf("Rotate90DegRight() = %v, want {3, 4}", v)
	}

	// Four 90-degree rotations return the original vector.
	orig := v
	for range 4 {
		v.Rotate90DegLeft()
	}
	if v != orig {
		t.Errorf("4x Rotate90DegLeft() = %v, want %v", v, orig)
	}
	for range 4 {
		v.Rotate90DegRight()
	}
	if v != orig {
		t.Errorf("4x Rotate90DegRight() = %v, want %v", v, orig)
	}
}

func TestNormalOrthogonality(t *testing.T) {
	const eps = 1e-6

	for _, v := range []T{{1, 0}, {0, 1}, {3, 4}, {-5, 12}} {
		cw := v.Normal()
		ccw := v.NormalCCW()

		if !PracticallyEquals(cw.Length(), 1, eps) {
			t.Errorf("%v.Normal().Length() = %v, want 1", v, cw.Length())
		}
		if !PracticallyEquals(ccw.Length(), 1, eps) {
			t.Errorf("%v.NormalCCW().Length() = %v, want 1", v, ccw.Length())
		}
		if !PracticallyEquals(Dot(&v, &cw), 0, eps) {
			t.Errorf("Dot(%v, Normal) = %v, want 0", v, Dot(&v, &cw))
		}
		if !PracticallyEquals(Dot(&v, &ccw), 0, eps) {
			t.Errorf("Dot(%v, NormalCCW) = %v, want 0", v, Dot(&v, &ccw))
		}
		if !IsRightWinding(&v, &cw) {
			t.Errorf("Normal() should be clockwise from %v", v)
		}
		if !IsLeftWinding(&v, &ccw) {
			t.Errorf("NormalCCW() should be counter-clockwise from %v", v)
		}
	}
}

func TestRotateAroundPoint(t *testing.T) {
	const eps = 1e-6

	pivot := T{1, 1}
	v := T{2, 1}
	ptr := v.RotateAroundPoint(&pivot, math.Pi/2)
	if ptr != &v {
		t.Errorf("RotateAroundPoint() did not return receiver pointer")
	}
	want := T{1, 2}
	if !v.PracticallyEquals(&want, eps) {
		t.Errorf("RotateAroundPoint({1,1}, pi/2) = %v, want %v", v, want)
	}

	// Pointer aliasing: rotating a point around itself must leave it unchanged.
	p := T{3, 4}
	p.RotateAroundPoint(&p, math.Pi/2)
	wantSelf := T{3, 4}
	if !p.PracticallyEquals(&wantSelf, eps) {
		t.Errorf("p.RotateAroundPoint(&p, pi/2) = %v, want %v", p, wantSelf)
	}
}

func TestDotAndCross(t *testing.T) {
	if got := Dot(&UnitX, &UnitY); got != 0 {
		t.Errorf("Dot(UnitX, UnitY) = %v, want 0", got)
	}
	a, b := T{2, 3}, T{4, -5}
	if got := Dot(&a, &b); got != -7 {
		t.Errorf("Dot(%v, %v) = %v, want -7", a, b, got)
	}
	if got := Dot(&a, &b); got != Dot(&b, &a) {
		t.Errorf("Dot is not commutative")
	}

	if got := Cross(&UnitX, &UnitY); got != 1 {
		t.Errorf("Cross(UnitX, UnitY) = %v, want 1", got)
	}
	if got := Cross(&UnitY, &UnitX); got != -1 {
		t.Errorf("Cross(UnitY, UnitX) = %v, want -1", got)
	}
	if got := Cross(&a, &b); got != -22 {
		t.Errorf("Cross(%v, %v) = %v, want -22", a, b, got)
	}
	if got := Cross(&a, &b); got != -Cross(&b, &a) {
		t.Errorf("Cross is not anticommutative")
	}
	if got := Cross(&a, &a); got != 0 {
		t.Errorf("Cross(a, a) = %v, want 0", got)
	}
}

func TestWindingEdgeCases(t *testing.T) {
	negX := T{-1, 0}
	if !IsLeftWinding(&UnitX, &UnitY) || IsRightWinding(&UnitX, &UnitY) {
		t.Errorf("UnitX -> UnitY should be left winding")
	}
	if !IsRightWinding(&UnitY, &UnitX) || IsLeftWinding(&UnitY, &UnitX) {
		t.Errorf("UnitY -> UnitX should be right winding")
	}
	// Parallel, anti-parallel, and zero vectors have no winding.
	for _, pair := range [][2]T{{UnitX, UnitX}, {UnitX, negX}, {UnitX, Zero}, {Zero, UnitY}} {
		if IsLeftWinding(&pair[0], &pair[1]) || IsRightWinding(&pair[0], &pair[1]) {
			t.Errorf("expected no winding for %v and %v", pair[0], pair[1])
		}
	}
}

func TestVecAngle(t *testing.T) {
	const eps = 1e-6

	tests := []struct {
		vec  T
		want float32
	}{
		{UnitX, 0},
		{UnitY, math.Pi / 2},
		{T{-1, 0}, math.Pi},
		{T{0, -1}, -math.Pi / 2},
		{T{1, 1}, math.Pi / 4},
		{T{-1, -1}, -3 * math.Pi / 4},
	}

	for _, tt := range tests {
		got := tt.vec.Angle()
		if !PracticallyEquals(got, tt.want, eps) {
			t.Errorf("%v.Angle() = %v, want %v", tt.vec, got, tt.want)
		}
	}
}

func TestInterpolate(t *testing.T) {
	const eps = 1e-6
	a := T{1, 2}
	b := T{5, 10}

	tests := []struct {
		t    float32
		want T
	}{
		{0, a},
		{0.25, T{2, 4}},
		{0.5, T{3, 6}},
		{1, b},
	}

	for _, tt := range tests {
		got := Interpolate(&a, &b, tt.t)
		if !got.PracticallyEquals(&tt.want, eps) {
			t.Errorf("Interpolate(%v, %v, %v) = %v, want %v", a, b, tt.t, got, tt.want)
		}
	}
}

func TestClampAndClamp01(t *testing.T) {
	min := T{-1, 0}
	max := T{2, 5}

	v := T{-3, 7}
	clamped := v.Clamped(&min, &max)
	if v != (T{-3, 7}) {
		t.Errorf("Clamped() mutated receiver")
	}
	if clamped != (T{-1, 5}) {
		t.Errorf("Clamped() = %v, want {-1, 5}", clamped)
	}
	if ptr := v.Clamp(&min, &max); ptr != &v {
		t.Errorf("Clamp() did not return receiver pointer")
	}
	if v != (T{-1, 5}) {
		t.Errorf("Clamp() = %v, want {-1, 5}", v)
	}

	v01 := T{-0.5, 1.5}
	c01 := v01.Clamped01()
	if v01 != (T{-0.5, 1.5}) {
		t.Errorf("Clamped01() mutated receiver")
	}
	if c01 != (T{0, 1}) {
		t.Errorf("Clamped01() = %v, want {0, 1}", c01)
	}
	if ptr := v01.Clamp01(); ptr != &v01 {
		t.Errorf("Clamp01() did not return receiver pointer")
	}
	if v01 != (T{0, 1}) {
		t.Errorf("Clamp01() = %v, want {0, 1}", v01)
	}
}

func TestLengthAndNormalize(t *testing.T) {
	const eps = 1e-6

	v := T{3, -4}
	if got := v.LengthSqr(); got != 25 {
		t.Errorf("%v.LengthSqr() = %v, want 25", v, got)
	}
	if got := v.Length(); !PracticallyEquals(got, 5, eps) {
		t.Errorf("%v.Length() = %v, want 5", v, got)
	}
	if got := Zero.Length(); got != 0 {
		t.Errorf("Zero.Length() = %v, want 0", got)
	}

	v.Normalize()
	want := T{0.6, -0.8}
	if !v.PracticallyEquals(&want, eps) {
		t.Errorf("Normalize() = %v, want %v", v, want)
	}
}

// TestAnglesOfExtremeLengths checks lengths whose squares overflow float32.
func TestAnglesOfExtremeLengths(t *testing.T) {
	const eps = 1e-6
	for _, length := range []float32{1, 1e10, 1e38} {
		for _, otherLength := range []float32{1, 1e10, 1e38} {
			a := T{length, 0}
			for _, test := range []struct {
				name                 string
				b                    T
				sinus, cosine, angle float32
			}{
				{"parallel", T{otherLength, 0}, 0, 1, 0},
				{"45 degrees", T{otherLength, otherLength}, math.Sqrt2 / 2, math.Sqrt2 / 2, math.Pi / 4},
				{"orthogonal", T{0, otherLength}, 1, 0, math.Pi / 2},
				{"opposite", T{-otherLength, 0}, 0, -1, math.Pi},
			} {
				if got := Sinus(&a, &test.b); !PracticallyEquals(got, test.sinus, eps) {
					t.Errorf("Sinus(%v, %v) = %v, want %v (%s)", a, test.b, got, test.sinus, test.name)
				}
				if got := Cosine(&a, &test.b); !PracticallyEquals(got, test.cosine, eps) {
					t.Errorf("Cosine(%v, %v) = %v, want %v (%s)", a, test.b, got, test.cosine, test.name)
				}
				if got := Angle(&a, &test.b); !PracticallyEquals(got, test.angle, eps) {
					t.Errorf("Angle(%v, %v) = %v, want %v (%s)", a, test.b, got, test.angle, test.name)
				}
			}
		}
		// Zero vectors have no direction
		a, zero := T{length, length}, T{}
		if got := Sinus(&a, &zero); got != 0 {
			t.Errorf("Sinus(%v, zero) = %v, want 0", a, got)
		}
		if got := Cosine(&zero, &a); got != 0 {
			t.Errorf("Cosine(zero, %v) = %v, want 0", a, got)
		}
	}
}

// TestAnglesOfLongAndShortVectors checks a pair where only
// the squared length of the short vector is out of range.
func TestAnglesOfLongAndShortVectors(t *testing.T) {
	const eps = 1e-6
	long, short := T{1e19, 0}, T{1e-23, 1e-23}
	if got := Sinus(&long, &short); !PracticallyEquals(got, math.Sqrt2/2, eps) {
		t.Errorf("Sinus = %v, want %v", got, math.Sqrt2/2)
	}
	if got := Cosine(&short, &long); !PracticallyEquals(got, math.Sqrt2/2, eps) {
		t.Errorf("Cosine = %v, want %v", got, math.Sqrt2/2)
	}
	if got := Angle(&long, &short); !PracticallyEquals(got, math.Pi/4, eps) {
		t.Errorf("Angle = %v, want %v", got, math.Pi/4)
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
			a := T{length, 0}
			b := T{cos, sin}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{cos, -sin}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{-cos, sin}
			if got := Angle(&a, &b); !(math.Abs(got-(math.Pi-angle)) <= eps) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, math.Pi-angle)
			}
		}
		// The products of the cross product don't cancel exactly for vectors
		// that are not on an axis, so only the absolute error is small.
		a, b := T{0.6, 0.8}, T{0.6*cos - 0.8*sin, 0.8*cos + 0.6*sin}
		if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps) {
			t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
		}
	}
}

func TestAngleOfTooShortVectors(t *testing.T) {
	a, zero := T{1, 0}, T{}
	// Cosine returns 0 for vectors that are too short
	if got := Angle(&a, &zero); !PracticallyEquals(got, math.Pi/2, 1e-6) {
		t.Errorf("Angle(%v, zero) = %v, want %v", a, got, math.Pi/2)
	}
}
