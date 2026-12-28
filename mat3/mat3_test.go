package mat3

import (
	"math"
	"testing"

	"github.com/ungerik/go3d/mat2"
	"github.com/ungerik/go3d/quaternion"
	"github.com/ungerik/go3d/vec2"
	"github.com/ungerik/go3d/vec3"
)

const EPSILON = 0.0001

// Some matrices used in multiple tests.
var (
	invertableMatrix1    = T{vec3.T{4, -2, 3}, vec3.T{8, -3, 5}, vec3.T{7, -2, 4}}
	invertedMatrix1      = T{vec3.T{-2, 2, -1}, vec3.T{3, -5, 4}, vec3.T{5, -6, 4}}
	nonInvertableMatrix1 = T{vec3.T{1, 1, 1}, vec3.T{1, 1, 1}, vec3.T{1, 1, 1}}
	nonInvertableMatrix2 = T{vec3.T{1, 1, 1}, vec3.T{1, 0, 1}, vec3.T{1, 1, 1}}

	testMatrix1 = T{
		vec3.T{0.38016528, -0.0661157, -0.008264462},
		vec3.T{-0.19834709, 0.33884296, -0.08264463},
		vec3.T{0.11570247, -0.28099173, 0.21487603},
	}

	testMatrix2 = T{
		vec3.T{23, -4, -0.5},
		vec3.T{-12, 20.5, -5},
		vec3.T{7, -17, 13},
	}

	row123Changed, _ = Parse("3 1 0.5   2 5 2   1 6 7")
)

func Test_ColsAndRows(t *testing.T) {
	A := testMatrix2

	a11 := A.Get(0, 0)
	a21 := A.Get(0, 1)
	a31 := A.Get(0, 2)

	a12 := A.Get(1, 0)
	a22 := A.Get(1, 1)
	a32 := A.Get(1, 2)

	a13 := A.Get(2, 0)
	a23 := A.Get(2, 1)
	a33 := A.Get(2, 2)

	correctReference := a11 == 23 && a21 == -4 && a31 == -0.5 &&
		a12 == -12 && a22 == 20.5 && a32 == -5 &&
		a13 == 7 && a23 == -17 && a33 == 13

	if !correctReference {
		t.Errorf("matrix ill referenced")
	}
}

func TestT_Transposed(t *testing.T) {
	matrix := T{
		vec3.T{1, 2, 3},
		vec3.T{4, 5, 6},
		vec3.T{7, 8, 9},
	}
	expectedMatrix := T{
		vec3.T{1, 4, 7},
		vec3.T{2, 5, 8},
		vec3.T{3, 6, 9},
	}

	transposedMatrix := matrix.Transposed()

	if transposedMatrix != expectedMatrix {
		t.Errorf("matrix transposed wrong: %v --> %v", matrix, transposedMatrix)
	}
}

func TestT_Transpose(t *testing.T) {
	matrix := T{
		vec3.T{10, 20, 30},
		vec3.T{40, 50, 60},
		vec3.T{70, 80, 90},
	}

	expectedMatrix := T{
		vec3.T{10, 40, 70},
		vec3.T{20, 50, 80},
		vec3.T{30, 60, 90},
	}

	transposedMatrix := matrix
	transposedMatrix.Transpose()

	if transposedMatrix != expectedMatrix {
		t.Errorf("matrix transposed wrong: %v --> %v", matrix, transposedMatrix)
	}
}

func TestDeterminant_2(t *testing.T) {
	detTwo := Ident
	detTwo[0][0] = 2
	if det := detTwo.Determinant(); det != 2 {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_3(t *testing.T) {
	scale2 := Ident.Scaled(2)
	if det := scale2.Determinant(); det != 2*2*2*1 {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_4(t *testing.T) {
	row1changed, _ := Parse("3 0 0   2 2 0   1 0 2")
	if det := row1changed.Determinant(); det != 12 {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_5(t *testing.T) {
	row12changed, _ := Parse("3 1 0   2 5 0   1 6 2")
	if det := row12changed.Determinant(); det != 26 {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_7(t *testing.T) {
	randomMatrix, err := Parse("0.43685 0.81673 0.63721   0.16600 0.40608 0.53479   0.37328 0.36436 0.56356")
	randomMatrix.Transpose()
	if err != nil {
		t.Errorf("Could not parse random matrix: %v", err)
	}
	if det := randomMatrix.Determinant(); PracticallyEquals(det, 0.043437) {
		t.Errorf("Wrong determinant for random sub 3x3 matrix: %f", det)
	}
}

func PracticallyEquals(value1 float32, value2 float32) bool {
	return math.Abs(float64(value1-value2)) > EPSILON
}

func TestDeterminant_6(t *testing.T) {
	row123changed := row123Changed
	if det := row123changed.Determinant(); det != 60.500 {
		t.Errorf("Wrong determinant for 3x3 matrix: %f", det)
	}
}

func TestDeterminant_1(t *testing.T) {
	detId := Ident.Determinant()
	if detId != 1 {
		t.Errorf("Wrong determinant for identity matrix: %f", detId)
	}
}

func TestMaskedBlock(t *testing.T) {
	m := row123Changed
	blockedExpected := mat2.T{vec2.T{5, 2}, vec2.T{6, 7}}
	if blocked := m.maskedBlock(0, 0); *blocked != blockedExpected {
		t.Errorf("Did not block 0,0 correctly: %#v", blocked)
	}
}

func TestAdjugate(t *testing.T) {
	adj := row123Changed

	// Computed in octave:
	adjExpected := T{
		vec3.T{23, -4, -0.5},
		vec3.T{-12, 20.5, -5},
		vec3.T{7, -17, 13},
	}

	adj.Adjugate()

	if adj != adjExpected {
		t.Errorf("Adjugate not computed correctly: %#v", adj)
	}
}

func TestAdjugated(t *testing.T) {
	sqrt2 := float32(math.Sqrt(2))
	A := T{
		vec3.T{1, 0, -1},
		vec3.T{0, sqrt2, 0},
		vec3.T{1, 0, 1},
	}

	expectedAdjugated := T{
		vec3.T{1.4142135623730951, -0, 1.4142135623730951},
		vec3.T{-0, 2, -0},
		vec3.T{-1.4142135623730951, -0, 1.4142135623730951},
	}

	adjA := A.Adjugated()

	if adjA != expectedAdjugated {
		t.Errorf("Adjugate not computed correctly: %v", adjA)
	}
}

func TestInvert_ok(t *testing.T) {
	inv := invertableMatrix1
	_, err := inv.Invert()

	if err != nil {
		t.Error("Inverse not computed correctly", err)
	}

	invExpected := invertedMatrix1
	if inv != invExpected {
		t.Errorf("Inverse not computed correctly: %#v", inv)
	}
}

func TestInvert_ok2(t *testing.T) {
	sqrt2 := float32(math.Sqrt(2))
	A := T{
		vec3.T{1, 0, -1},
		vec3.T{0, sqrt2, 0},
		vec3.T{1, 0, 1},
	}

	expectedInverted := T{
		vec3.T{0.5, 0, 0.5},
		vec3.T{0, 0.7071067811865475, 0},
		vec3.T{-0.5, 0, 0.5},
	}

	invA, err := A.Inverted()
	if err != nil {
		t.Error("Inverse not computed correctly", err)
	}

	if !invA.PracticallyEquals(&expectedInverted, EPSILON) {
		t.Errorf("Inverse not computed correctly: %v", A)
	}
}

func TestInvert_nok_1(t *testing.T) {
	inv := nonInvertableMatrix1
	_, err := inv.Inverted()
	if err == nil {
		t.Error("Inverse should not be possible", err)
	}
}

func TestInvert_nok_2(t *testing.T) {
	inv := nonInvertableMatrix2
	_, err := inv.Inverted()
	if err == nil {
		t.Error("Inverse should not be possible", err)
	}
}

func BenchmarkAssignMul(b *testing.B) {
	m1 := testMatrix1
	m2 := testMatrix2
	var mMult T
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mMult.AssignMul(&m1, &m2)
	}
}

func TestIsZeroEps(t *testing.T) {
	tests := []struct {
		name    string
		mat     T
		epsilon float32
		want    bool
	}{
		{"exact zero", Zero, 0.0001, true},
		{"within epsilon", T{vec3.T{0.00001, -0.00001, 0.00001}, vec3.T{-0.00001, 0.00001, -0.00001}, vec3.T{0.00001, -0.00001, 0.00001}}, 0.0001, true},
		{"at epsilon boundary", T{vec3.T{0.0001, 0.0001, 0.0001}, vec3.T{0.0001, 0.0001, 0.0001}, vec3.T{0.0001, 0.0001, 0.0001}}, 0.0001, true},
		{"outside epsilon", T{vec3.T{0.001, 0, 0}, vec3.T{0, 0, 0}, vec3.T{0, 0, 0}}, 0.0001, false},
		{"one element outside", T{vec3.T{0.00001, 0.00001, 0.00001}, vec3.T{0.001, 0.00001, 0.00001}, vec3.T{0.00001, 0.00001, 0.00001}}, 0.0001, false},
		{"negative outside epsilon", T{vec3.T{-0.001, 0, 0}, vec3.T{0, 0, 0}, vec3.T{0, 0, 0}}, 0.0001, false},
		{"identity matrix", Ident, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mat.IsZeroEps(tt.epsilon); got != tt.want {
				t.Errorf("IsZeroEps() = %v, want %v for mat with epsilon %v", got, tt.want, tt.epsilon)
			}
		})
	}
}

func TestAssignMat2x2ColumnMajor(t *testing.T) {
	sub := mat2.T{
		vec2.T{1, 2},
		vec2.T{3, 4},
	}
	want := T{
		vec3.T{1, 2, 0},
		vec3.T{3, 4, 0},
		vec3.T{0, 0, 1},
	}

	var m T
	m.AssignMat2x2(&sub)
	if m != want {
		t.Errorf("AssignMat2x2(%v) = %v, want %v", sub, m, want)
	}
}

func TestAssignMulAliasing(t *testing.T) {
	a := testMatrix1
	b := testMatrix2

	var wantAB, wantAA T
	wantAB.AssignMul(&a, &b)
	wantAA.AssignMul(&a, &a)

	got := a
	got.AssignMul(&got, &b)
	if got != wantAB {
		t.Errorf("a.AssignMul(&a, &b) = %v, want %v", got, wantAB)
	}

	got = b
	got.AssignMul(&a, &got)
	if got != wantAB {
		t.Errorf("b.AssignMul(&a, &b) = %v, want %v", got, wantAB)
	}

	got = a
	got.AssignMul(&got, &got)
	if got != wantAA {
		t.Errorf("a.AssignMul(&a, &a) = %v, want %v", got, wantAA)
	}
}

func TestInvertSingularDoesNotMutateZero(t *testing.T) {
	zeroBefore := Zero
	for _, singular := range []T{Zero, nonInvertableMatrix1, nonInvertableMatrix2} {
		m := singular
		res, err := m.Invert()
		if res != nil || err == nil {
			t.Errorf("Invert() on singular %v = (%v, %v), want (nil, non-nil error)", singular, res, err)
		}
		if m != singular {
			t.Errorf("Invert() mutated singular receiver: got %v, want %v", m, singular)
		}
		if Zero != zeroBefore {
			t.Errorf("Invert() mutated package Zero: got %v, want %v", Zero, zeroBefore)
		}
	}
}

func TestAxisRotationsRightHanded(t *testing.T) {
	halfPi := float32(math.Pi / 2)

	tests := []struct {
		name  string
		build func(*T)
		in    vec3.T
		want  vec3.T
	}{
		{"Rx(pi/2)*Y = Z", func(m *T) { m.AssignXRotation(halfPi) }, vec3.UnitY, vec3.UnitZ},
		{"Ry(pi/2)*Z = X", func(m *T) { m.AssignYRotation(halfPi) }, vec3.UnitZ, vec3.UnitX},
		{"Rz(pi/2)*X = Y", func(m *T) { m.AssignZRotation(halfPi) }, vec3.UnitX, vec3.UnitY},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r T
			tt.build(&r)

			got := r.MulVec3(&tt.in)
			if !got.PracticallyEquals(&tt.want, EPSILON) {
				t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
			}

			rT := r.Transposed()
			var orth T
			orth.AssignMul(&rT, &r)
			if !orth.PracticallyEquals(&Ident, EPSILON) {
				t.Errorf("%s: R^T*R = %v, want Ident", tt.name, orth)
			}

			if det := r.Determinant(); math.Abs(float64(det-1)) > EPSILON {
				t.Errorf("%s: det(R) = %v, want 1", tt.name, det)
			}
		})
	}
}

func TestQuaternionRoundTrip(t *testing.T) {
	// Covers all 4 Shepperd trace/diagonal branches with both axis-aligned 180 deg
	// and non-axis-aligned rotations.
	tests := []struct {
		name   string
		q      quaternion.T
		branch string
	}{
		{"trace positive", quaternion.FromAxisAngle(&vec3.T{1, 2, 3}, float32(math.Pi/3)), "tr"},
		{"180 deg X", quaternion.FromXAxisAngle(float32(math.Pi)), "x"},
		{"180 deg Y", quaternion.FromYAxisAngle(float32(math.Pi)), "y"},
		{"180 deg Z", quaternion.FromZAxisAngle(float32(math.Pi)), "z"},
		{"tilted X dominant", quaternion.FromAxisAngle(&vec3.T{3, 1, 1}, float32(0.85*math.Pi)), "x"},
		{"tilted Y dominant", quaternion.FromAxisAngle(&vec3.T{1, 3, 1}, float32(0.85*math.Pi)), "y"},
		{"tilted Z dominant", quaternion.FromAxisAngle(&vec3.T{1, 1, 3}, float32(0.85*math.Pi)), "z"},
	}

	sample := vec3.T{1.5, -2.25, 0.75}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.q.Normalized()
			var m T
			m.AssignQuaternion(&q)

			// Verify the intended Shepperd branch is exercised.
			tr := m.Trace()
			switch tt.branch {
			case "tr":
				if !(tr > 0) {
					t.Fatalf("expected tr > 0, got %v", tr)
				}
			case "x":
				if tr > 0 || !(m[0][0] > m[1][1] && m[0][0] > m[2][2]) {
					t.Fatalf("expected x-dominant branch, got tr=%v diag=(%v,%v,%v)", tr, m[0][0], m[1][1], m[2][2])
				}
			case "y":
				if tr > 0 || m[0][0] > m[1][1] || !(m[1][1] > m[2][2]) {
					t.Fatalf("expected y-dominant branch, got tr=%v diag=(%v,%v,%v)", tr, m[0][0], m[1][1], m[2][2])
				}
			case "z":
				if tr > 0 || m[0][0] > m[2][2] || m[1][1] > m[2][2] {
					t.Fatalf("expected z-dominant branch, got tr=%v diag=(%v,%v,%v)", tr, m[0][0], m[1][1], m[2][2])
				}
			}

			// Agreement with quaternion.RotatedVec3.
			fromMat := m.MulVec3(&sample)
			fromQuat := q.RotatedVec3(&sample)
			if !fromMat.PracticallyEquals(&fromQuat, EPSILON) {
				t.Errorf("M*v = %v != q.RotatedVec3(v) = %v", fromMat, fromQuat)
			}

			// Round-trip: q -> M -> q2 -> M2.
			q2 := m.Quaternion()
			if dot := math.Abs(float64(quaternion.Dot(&q, &q2))); math.Abs(dot-1) > EPSILON {
				t.Errorf("|dot(q, q2)| = %v, want 1 (q=%v, q2=%v)", dot, q, q2)
			}
			var m2 T
			m2.AssignQuaternion(&q2)
			if !m.PracticallyEquals(&m2, EPSILON) {
				t.Errorf("reconstructed matrix differs: got %v, want %v", m2, m)
			}
		})
	}
}

func TestEulerRotationRoundTrip(t *testing.T) {
	halfPi := float32(math.Pi / 2)

	tests := []struct {
		name       string
		h, p, r    float32
		gimbalLock bool
	}{
		{"general", 0.6, -0.4, 1.1, false},
		{"negative angles", -1.2, 0.7, -0.5, false},
		{"gimbal lock +pi/2", 0.5, halfPi, 0.3, true},
		{"gimbal lock -pi/2", -0.7, -halfPi, 0.4, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m, m2 T
			m.AssignEulerRotation(tt.h, tt.p, tt.r)
			h2, p2, r2 := m.ExtractEulerAngles()
			m2.AssignEulerRotation(h2, p2, r2)

			if !m.PracticallyEquals(&m2, EPSILON) {
				t.Errorf("reconstructed matrix differs: got %v, want %v", m2, m)
			}
			if !tt.gimbalLock {
				if math.Abs(float64(h2-tt.h)) > EPSILON || math.Abs(float64(p2-tt.p)) > EPSILON || math.Abs(float64(r2-tt.r)) > EPSILON {
					t.Errorf("extracted (%v, %v, %v), want (%v, %v, %v)", h2, p2, r2, tt.h, tt.p, tt.r)
				}
			}
		})
	}

	// Floating-point overshoot beyond [-1, 1] in mat[1][2] must clamp instead of returning NaN.
	for _, sinP := range []float32{1.0001, -1.0001} {
		m := Ident
		m[1][2] = sinP
		h, p, r := m.ExtractEulerAngles()
		if math.IsNaN(float64(h)) || math.IsNaN(float64(p)) || math.IsNaN(float64(r)) {
			t.Errorf("ExtractEulerAngles() with mat[1][2]=%v returned NaN: (%v, %v, %v)", sinP, h, p, r)
		}
	}
}

func TestAssignCoordinateSystemAndIsReflective(t *testing.T) {
	// Right-handed orthonormal basis.
	x := vec3.T{0, 1, 0}
	y := vec3.T{0, 0, 1}
	z := vec3.T{1, 0, 0}

	var m T
	m.AssignCoordinateSystem(&x, &y, &z)

	// World-to-local: basis vectors map to canonical axes.
	if got := m.MulVec3(&x); !got.PracticallyEquals(&vec3.UnitX, EPSILON) {
		t.Errorf("M*x = %v, want UnitX", got)
	}
	if got := m.MulVec3(&y); !got.PracticallyEquals(&vec3.UnitY, EPSILON) {
		t.Errorf("M*y = %v, want UnitY", got)
	}
	if got := m.MulVec3(&z); !got.PracticallyEquals(&vec3.UnitZ, EPSILON) {
		t.Errorf("M*z = %v, want UnitZ", got)
	}
	if m.IsReflective() {
		t.Errorf("right-handed basis reported IsReflective() = true")
	}

	// Left-handed basis (negated Z) is reflective.
	negZ := z.Inverted()
	m.AssignCoordinateSystem(&x, &y, &negZ)
	if !m.IsReflective() {
		t.Errorf("left-handed basis reported IsReflective() = false")
	}
}
