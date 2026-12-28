package vec3

import (
	math "github.com/chewxy/math32"

	"testing"
)

func TestBoxIntersection(t *testing.T) {
	bb1 := Box{T{0, 0, 0}, T{1, 1, 1}}
	bb2 := Box{T{1, 1, 1}, T{2, 2, 2}}
	if !bb1.Intersects(&bb2) {
		t.Fail()
	}

	bb3 := Box{T{1, 2, 1}, T{2, 3, 2}}
	if bb1.Intersects(&bb3) {
		t.Fail()
	}
}

func TestAdd(t *testing.T) {
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{10, 10, 10}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{10, 10, 10}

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
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{1, 2, 3}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{10, 10, 10}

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
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{-8, -6, -4}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{-8, -6, -4}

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
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{1, 2, 3}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{-8, -6, -4}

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
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{9, 16, 21}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{9, 16, 21}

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
	v1 := T{1, 2, 3}
	v2 := T{9, 8, 7}

	expectedV1 := T{1, 2, 3}
	expectedV2 := T{9, 8, 7}
	expectedV3 := T{9, 16, 21}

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
		{a: T{1, 0, 0}, b: T{1, 0, 0}, expectedAngle: 0 * radFor45deg, name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0, 0}, b: T{1, 1, 0}, expectedAngle: 1 * radFor45deg, name: "45 degree angle"},
		{a: T{1, 0, 0}, b: T{0, 1, 0}, expectedAngle: 2 * radFor45deg, name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{-1, 1, 0}, expectedAngle: 3 * radFor45deg, name: "135 degree angle"},
		{a: T{1, 0, 0}, b: T{-1, 0, 0}, expectedAngle: 4 * radFor45deg, name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0, 0}, b: T{-1, -1, 0}, expectedAngle: (8 - 5) * radFor45deg, name: "225 degree angle"},
		{a: T{1, 0, 0}, b: T{0, -1, 0}, expectedAngle: (8 - 6) * radFor45deg, name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{1, -1, 0}, expectedAngle: (8 - 7) * radFor45deg, name: "315 degree angle"},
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
		{a: T{1, 0, 0}, b: T{1, 0, 0}, expectedCosine: math.Cos(0 * radFor45deg), name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0, 0}, b: T{1, 1, 0}, expectedCosine: math.Cos(1 * radFor45deg), name: "45 degree angle"},
		{a: T{1, 0, 0}, b: T{0, 1, 0}, expectedCosine: math.Cos(2 * radFor45deg), name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{-1, 1, 0}, expectedCosine: math.Cos(3 * radFor45deg), name: "135 degree angle"},
		{a: T{1, 0, 0}, b: T{-1, 0, 0}, expectedCosine: math.Cos(4 * radFor45deg), name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0, 0}, b: T{-1, -1, 0}, expectedCosine: math.Cos(5 * radFor45deg), name: "225 degree angle"},
		{a: T{1, 0, 0}, b: T{0, -1, 0}, expectedCosine: math.Cos(6 * radFor45deg), name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{1, -1, 0}, expectedCosine: math.Cos(7 * radFor45deg), name: "315 degree angle"},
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
		{a: T{1, 0, 0}, b: T{1, 0, 0}, expectedSine: math.Sin(0 * radFor45deg), name: "0/360 degree angle, equal/parallell vectors"},
		{a: T{1, 0, 0}, b: T{1, 1, 0}, expectedSine: math.Sin(1 * radFor45deg), name: "45 degree angle"},
		{a: T{1, 0, 0}, b: T{0, 1, 0}, expectedSine: math.Sin(2 * radFor45deg), name: "90 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{-1, 1, 0}, expectedSine: math.Sin(3 * radFor45deg), name: "135 degree angle"},
		{a: T{1, 0, 0}, b: T{-1, 0, 0}, expectedSine: math.Sin(4 * radFor45deg), name: "180 degree angle, inverted/anti parallell vectors"},
		{a: T{1, 0, 0}, b: T{-1, -1, 0}, expectedSine: math.Abs(math.Sin(5 * radFor45deg)), name: "225 degree angle"},
		{a: T{1, 0, 0}, b: T{0, -1, 0}, expectedSine: math.Abs(math.Sin(6 * radFor45deg)), name: "270 degree angle, orthogonal vectors"},
		{a: T{1, 0, 0}, b: T{1, -1, 0}, expectedSine: math.Abs(math.Sin(7 * radFor45deg)), name: "315 degree angle"},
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

func TestIsZeroEps(t *testing.T) {
	tests := []struct {
		name    string
		vec     T
		epsilon float32
		want    bool
	}{
		{"exact zero", T{0, 0, 0}, 0.0001, true},
		{"within epsilon", T{0.00001, -0.00001, 0.00001}, 0.0001, true},
		{"at epsilon boundary", T{0.0001, 0.0001, 0.0001}, 0.0001, true},
		{"outside epsilon", T{0.001, 0, 0}, 0.0001, false},
		{"one component outside", T{0.00001, 0.001, 0.00001}, 0.0001, false},
		{"negative outside epsilon", T{-0.001, 0, 0}, 0.0001, false},
		{"large values", T{1.0, 2.0, 3.0}, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vec.IsZeroEps(tt.epsilon); got != tt.want {
				t.Errorf("IsZeroEps() = %v, want %v for vec %v with epsilon %v", got, tt.want, tt.vec, tt.epsilon)
			}
		})
	}
}

func TestDot(t *testing.T) {
	if got := Dot(&UnitX, &UnitY); got != 0 {
		t.Errorf("Dot(UnitX, UnitY) = %v, want 0", got)
	}
	if got := Dot(&UnitX, &UnitX); got != 1 {
		t.Errorf("Dot(UnitX, UnitX) = %v, want 1", got)
	}
	a := T{1, 2, 3}
	b := T{4, -5, 6}
	if got := Dot(&a, &b); got != 12 {
		t.Errorf("Dot(%v, %v) = %v, want 12", a, b, got)
	}
	if Dot(&a, &b) != Dot(&b, &a) {
		t.Errorf("Dot is not commutative")
	}
}

func TestCross(t *testing.T) {
	// Right-hand rule basis products.
	if got := Cross(&UnitX, &UnitY); got != UnitZ {
		t.Errorf("Cross(UnitX, UnitY) = %v, want %v", got, UnitZ)
	}
	if got := Cross(&UnitY, &UnitZ); got != UnitX {
		t.Errorf("Cross(UnitY, UnitZ) = %v, want %v", got, UnitX)
	}
	if got := Cross(&UnitZ, &UnitX); got != UnitY {
		t.Errorf("Cross(UnitZ, UnitX) = %v, want %v", got, UnitY)
	}

	// Anticommutativity and orthogonality.
	a := T{2, -3, 4}
	b := T{-1, 5, 2}
	ab := Cross(&a, &b)
	ba := Cross(&b, &a)
	if ab != ba.Inverted() {
		t.Errorf("Cross not anticommutative: a×b=%v, b×a=%v", ab, ba)
	}
	if got := Cross(&a, &a); got != Zero {
		t.Errorf("Cross(a, a) = %v, want Zero", got)
	}
	if !PracticallyEquals(Dot(&ab, &a), 0, 1e-5) || !PracticallyEquals(Dot(&ab, &b), 0, 1e-5) {
		t.Errorf("Cross(%v, %v) = %v is not orthogonal to inputs", a, b, ab)
	}
}

func TestDistance(t *testing.T) {
	const eps = 1e-6
	a := T{1, 2, 3}
	b := T{4, 6, 3}

	if got := SquareDistance(&a, &b); got != 25 {
		t.Errorf("SquareDistance(%v, %v) = %v, want 25", a, b, got)
	}
	if got := Distance(&a, &b); !PracticallyEquals(got, 5, eps) {
		t.Errorf("Distance(%v, %v) = %v, want 5", a, b, got)
	}
	if got := Distance(&b, &a); !PracticallyEquals(got, 5, eps) {
		t.Errorf("Distance(%v, %v) = %v, want 5", b, a, got)
	}
	if got := Distance(&a, &a); got != 0 {
		t.Errorf("Distance(a, a) = %v, want 0", got)
	}
}

func TestLengthAndNormalize(t *testing.T) {
	const eps = 1e-6

	v := T{2, -3, 6}
	if got := v.LengthSqr(); got != 49 {
		t.Errorf("%v.LengthSqr() = %v, want 49", v, got)
	}
	if got := v.Length(); !PracticallyEquals(got, 7, eps) {
		t.Errorf("%v.Length() = %v, want 7", v, got)
	}

	orig := v
	normCopy := v.Normalized()
	if v != orig {
		t.Errorf("Normalized() mutated receiver")
	}
	want := T{2.0 / 7.0, -3.0 / 7.0, 6.0 / 7.0}
	if !normCopy.PracticallyEquals(&want, eps) {
		t.Errorf("Normalized() = %v, want %v", normCopy, want)
	}

	if ptr := v.Normalize(); ptr != &v {
		t.Errorf("Normalize() did not return receiver pointer")
	}
	if !v.PracticallyEquals(&want, eps) {
		t.Errorf("Normalize() = %v, want %v", v, want)
	}

	// Zero and tiny vectors below Epsilon stay unchanged.
	z := Zero
	z.Normalize()
	if z != Zero {
		t.Errorf("Zero.Normalize() = %v, want Zero", z)
	}
}

func TestInterpolate(t *testing.T) {
	const eps = 1e-6
	a := T{1, 2, 3}
	b := T{5, 6, 11}

	tests := []struct {
		t    float32
		want T
	}{
		{0, a},
		{0.25, T{2, 3, 5}},
		{0.5, T{3, 4, 7}},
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
	min := T{-1, 0, 2}
	max := T{2, 5, 4}

	v := T{-3, 7, 3}
	clamped := v.Clamped(&min, &max)
	if v != (T{-3, 7, 3}) {
		t.Errorf("Clamped() mutated receiver")
	}
	if clamped != (T{-1, 5, 3}) {
		t.Errorf("Clamped() = %v, want {-1, 5, 3}", clamped)
	}
	if ptr := v.Clamp(&min, &max); ptr != &v {
		t.Errorf("Clamp() did not return receiver pointer")
	}
	if v != (T{-1, 5, 3}) {
		t.Errorf("Clamp() = %v, want {-1, 5, 3}", v)
	}

	v01 := T{-0.5, 0.5, 1.5}
	c01 := v01.Clamped01()
	if v01 != (T{-0.5, 0.5, 1.5}) {
		t.Errorf("Clamped01() mutated receiver")
	}
	if c01 != (T{0, 0.5, 1}) {
		t.Errorf("Clamped01() = %v, want {0, 0.5, 1}", c01)
	}
	if ptr := v01.Clamp01(); ptr != &v01 {
		t.Errorf("Clamp01() did not return receiver pointer")
	}
	if v01 != (T{0, 0.5, 1}) {
		t.Errorf("Clamp01() = %v, want {0, 0.5, 1}", v01)
	}
}

func TestNormal(t *testing.T) {
	const eps = 1e-5

	tests := []struct {
		name string
		vec  T
	}{
		{"UnitX", UnitX},
		{"UnitY", UnitY},
		{"UnitZ", UnitZ},
		{"neg UnitZ", T{0, 0, -1}},
		{"general", T{1, 2, 3}},
		{"negative general", T{-3, 4, -5}},
		{"Zero", Zero},
		{"small 1e-5", T{1e-5, 0, 0}},
		{"small 1e-9", T{1e-9, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := tt.vec.Normal()
			if !PracticallyEquals(n.Length(), 1, eps) {
				t.Errorf("%v.Normal() = %v has length %v, want 1", tt.vec, n, n.Length())
			}
			if !tt.vec.IsZero() {
				unit := tt.vec.Scaled(1 / tt.vec.Length())
				if dot := Dot(&unit, &n); !PracticallyEquals(dot, 0, eps) {
					t.Errorf("%v.Normal() = %v is not orthogonal (dot=%v)", tt.vec, n, dot)
				}
			}
		})
	}
}

func BenchmarkLength(b *testing.B) {
	v := T{1, 2, 3}
	for b.Loop() {
		v.Length()
	}
}

func BenchmarkNormalized(b *testing.B) {
	v := T{1, 2, 3}
	for b.Loop() {
		v.Normalized()
	}
}

// TestAnglesOfExtremeLengths checks lengths whose squares overflow float32.
func TestAnglesOfExtremeLengths(t *testing.T) {
	const eps = 1e-6
	for _, length := range []float32{1, 1e10, 1e38} {
		for _, otherLength := range []float32{1, 1e10, 1e38} {
			a := T{length, 0, 0}
			for _, test := range []struct {
				name                 string
				b                    T
				sinus, cosine, angle float32
			}{
				{"parallel", T{otherLength, 0, 0}, 0, 1, 0},
				{"45 degrees", T{otherLength, otherLength, 0}, math.Sqrt2 / 2, math.Sqrt2 / 2, math.Pi / 4},
				{"orthogonal", T{0, otherLength, 0}, 1, 0, math.Pi / 2},
				{"opposite", T{-otherLength, 0, 0}, 0, -1, math.Pi},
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
		a, zero := T{length, length, 0}, T{}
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
	long, short := T{1e19, 0, 0}, T{1e-23, 1e-23, 0}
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
			a := T{length, 0, 0}
			b := T{cos, sin, 0}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{cos, -sin, 0}
			if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps*angle) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
			}
			b = T{-cos, sin, 0}
			if got := Angle(&a, &b); !(math.Abs(got-(math.Pi-angle)) <= eps) {
				t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, math.Pi-angle)
			}
		}
		// The products of the cross product don't cancel exactly for vectors
		// that are not on an axis, so only the absolute error is small.
		a := T{0.36, 0.48, 0.8}
		b := T{0.36*cos - 0.8*sin, 0.48*cos + 0.6*sin, 0.8 * cos}
		if got := Angle(&a, &b); !(math.Abs(got-angle) <= eps) {
			t.Errorf("Angle(%v, %v) = %v, want %v", a, b, got, angle)
		}
	}
}

func TestAngleOfTooShortVectors(t *testing.T) {
	a, zero := T{1, 0, 0}, T{}
	// Cosine returns 0 for vectors that are too short
	if got := Angle(&a, &zero); !PracticallyEquals(got, math.Pi/2, 1e-6) {
		t.Errorf("Angle(%v, zero) = %v, want %v", a, got, math.Pi/2)
	}
}
