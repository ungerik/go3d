package mat4

import (
	"math"
	"testing"

	"github.com/ungerik/go3d/float64/mat2"
	"github.com/ungerik/go3d/float64/mat3"
	"github.com/ungerik/go3d/float64/quaternion"
	"github.com/ungerik/go3d/float64/vec2"
	"github.com/ungerik/go3d/float64/vec3"
	"github.com/ungerik/go3d/float64/vec4"
)

const EPSILON = 0.0000001

func TestIsZeroEps(t *testing.T) {
	tests := []struct {
		name    string
		mat     T
		epsilon float64
		want    bool
	}{
		{"exact zero", Zero, 0.0001, true},
		{"within epsilon", T{vec4.T{0.00001, -0.00001, 0.00001, -0.00001}, vec4.T{-0.00001, 0.00001, -0.00001, 0.00001}, vec4.T{0.00001, -0.00001, 0.00001, -0.00001}, vec4.T{-0.00001, 0.00001, -0.00001, 0.00001}}, 0.0001, true},
		{"at epsilon boundary", T{vec4.T{0.0001, 0.0001, 0.0001, 0.0001}, vec4.T{0.0001, 0.0001, 0.0001, 0.0001}, vec4.T{0.0001, 0.0001, 0.0001, 0.0001}, vec4.T{0.0001, 0.0001, 0.0001, 0.0001}}, 0.0001, true},
		{"outside epsilon", T{vec4.T{0.001, 0, 0, 0}, vec4.T{0, 0, 0, 0}, vec4.T{0, 0, 0, 0}, vec4.T{0, 0, 0, 0}}, 0.0001, false},
		{"one element outside", T{vec4.T{0.00001, 0.00001, 0.00001, 0.00001}, vec4.T{0.001, 0.00001, 0.00001, 0.00001}, vec4.T{0.00001, 0.00001, 0.00001, 0.00001}, vec4.T{0.00001, 0.00001, 0.00001, 0.00001}}, 0.0001, false},
		{"negative outside epsilon", T{vec4.T{-0.001, 0, 0, 0}, vec4.T{0, 0, 0, 0}, vec4.T{0, 0, 0, 0}, vec4.T{0, 0, 0, 0}}, 0.0001, false},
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

func TestScale(t *testing.T) {
	m := Ident
	m.Scale(2.5)

	expected := Ident
	expected[0][0] = 2.5
	expected[1][1] = 2.5
	expected[2][2] = 2.5

	if m != expected {
		t.Errorf("Scale() failed: got %v, want %v", m, expected)
	}
}

func TestScaled(t *testing.T) {
	m := Ident
	result := m.Scaled(2.5)

	// Original should be unchanged
	if m != Ident {
		t.Errorf("Scaled() modified original matrix")
	}

	expected := Ident
	expected[0][0] = 2.5
	expected[1][1] = 2.5
	expected[2][2] = 2.5

	if result != expected {
		t.Errorf("Scaled() failed: got %v, want %v", result, expected)
	}
}

func TestTrace(t *testing.T) {
	m := Ident
	if trace := m.Trace(); trace != 4.0 {
		t.Errorf("Trace() of identity should be 4.0, got %f", trace)
	}

	m[0][0] = 2
	m[1][1] = 3
	m[2][2] = 5
	m[3][3] = 7
	if trace := m.Trace(); trace != 17.0 {
		t.Errorf("Trace() should be 17.0, got %f", trace)
	}
}

func TestTrace3(t *testing.T) {
	m := Ident
	if trace := m.Trace3(); trace != 3.0 {
		t.Errorf("Trace3() of identity should be 3.0, got %f", trace)
	}

	m[0][0] = 2
	m[1][1] = 3
	m[2][2] = 5
	m[3][3] = 7 // Should not be included in Trace3
	if trace := m.Trace3(); trace != 10.0 {
		t.Errorf("Trace3() should be 10.0, got %f", trace)
	}
}

func TestAssignMul(t *testing.T) {
	m1, _ := Parse("1 0 0 0 0 1 0 0 0 0 1 0 3 5 7 1")
	m2, _ := Parse("1 0 0 0 0 1 0 0 0 0 1 0 2 4 8 1")
	var result T
	result.AssignMul(&m1, &m2)
	expected, _ := Parse("1 0 0 0 0 1 0 0 0 0 1 0 5 9 15 1")

	if result != expected {
		t.Errorf("AssignMul() incorrect: got %v, want %v", result, expected)
	}
}

func TestMulVec4vsTransformVec4(t *testing.T) {
	m, _ := Parse("2 0 0 0 0 3 0 0 0 0 4 0 1 2 3 1")
	v := vec4.T{1, 2, 3, 1}

	// Method 1: MulVec4
	result1 := m.MulVec4(&v)

	// Method 2: TransformVec4
	result2 := v
	m.TransformVec4(&result2)

	if math.Abs(result1[0]-result2[0]) > EPSILON ||
		math.Abs(result1[1]-result2[1]) > EPSILON ||
		math.Abs(result1[2]-result2[2]) > EPSILON ||
		math.Abs(result1[3]-result2[3]) > EPSILON {
		t.Errorf("MulVec4 and TransformVec4 differ: %v vs %v", result1, result2)
	}
}

func TestMulVec3vsTransformVec3(t *testing.T) {
	m, _ := Parse("2 0 0 0 0 3 0 0 0 0 4 0 1 2 3 1")
	v := vec3.T{1, 2, 3}

	// Method 1: MulVec3
	result1 := m.MulVec3(&v)

	// Method 2: TransformVec3
	result2 := v
	m.TransformVec3(&result2)

	if math.Abs(result1[0]-result2[0]) > EPSILON ||
		math.Abs(result1[1]-result2[1]) > EPSILON ||
		math.Abs(result1[2]-result2[2]) > EPSILON {
		t.Errorf("MulVec3 and TransformVec3 differ: %v vs %v", result1, result2)
	}
}

func TestTranspose(t *testing.T) {
	m, _ := Parse("1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16")
	original := m
	m.Transpose()

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if m[i][j] != original[j][i] {
				t.Errorf("Transpose failed at [%d][%d]: got %f, want %f", i, j, m[i][j], original[j][i])
			}
		}
	}
}

func TestParseAndString(t *testing.T) {
	original := "1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16"
	m, err := Parse(original)
	if err != nil {
		t.Errorf("Parse() failed: %v", err)
	}

	// Parse and stringify should preserve values
	m2, err := Parse(m.String())
	if err != nil {
		t.Errorf("Parse() of String() failed: %v", err)
	}

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if math.Abs(m[i][j]-m2[i][j]) > EPSILON {
				t.Errorf("Parse/String roundtrip failed at [%d][%d]", i, j)
			}
		}
	}
}

func TestIdentity(t *testing.T) {
	// Identity matrix should have 1s on diagonal, 0s elsewhere
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			expected := 0.0
			if i == j {
				expected = 1.0
			}
			if Ident[i][j] != expected {
				t.Errorf("Identity matrix incorrect at [%d][%d]: got %f, want %f", i, j, Ident[i][j], expected)
			}
		}
	}
}

func TestZero(t *testing.T) {
	// Zero matrix should have all 0s
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if Zero[i][j] != 0 {
				t.Errorf("Zero matrix incorrect at [%d][%d]: got %f, want 0", i, j, Zero[i][j])
			}
		}
	}
}

func mat4ApproxEqual(a, b *T, eps float64) bool {
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			if math.Abs(a[col][row]-b[col][row]) > eps {
				return false
			}
		}
	}
	return true
}

func TestAssignMat2x2AndMat3x3ColumnMajor(t *testing.T) {
	sub2 := mat2.T{
		vec2.T{1, 2},
		vec2.T{3, 4},
	}
	want2 := T{
		vec4.T{1, 2, 0, 0},
		vec4.T{3, 4, 0, 0},
		vec4.T{0, 0, 1, 0},
		vec4.T{0, 0, 0, 1},
	}
	var m T
	m.AssignMat2x2(&sub2)
	if m != want2 {
		t.Errorf("AssignMat2x2(%v) = %v, want %v", sub2, m, want2)
	}

	sub3 := mat3.T{
		vec3.T{1, 2, 3},
		vec3.T{4, 5, 6},
		vec3.T{7, 8, 9},
	}
	want3 := T{
		vec4.T{1, 2, 3, 0},
		vec4.T{4, 5, 6, 0},
		vec4.T{7, 8, 9, 0},
		vec4.T{0, 0, 0, 1},
	}
	m.AssignMat3x3(&sub3)
	if m != want3 {
		t.Errorf("AssignMat3x3(%v) = %v, want %v", sub3, m, want3)
	}
}

func TestAssignMulAliasing(t *testing.T) {
	a := T{
		vec4.T{1, 2, 3, 4},
		vec4.T{5, 6, 7, 8},
		vec4.T{9, 10, 11, 12},
		vec4.T{13, 14, 15, 16},
	}
	b := T{
		vec4.T{16, 15, 14, 13},
		vec4.T{12, 11, 10, 9},
		vec4.T{8, 7, 6, 5},
		vec4.T{4, 3, 2, 1},
	}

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

func TestAxisRotationsRightHanded(t *testing.T) {
	halfPi := math.Pi / 2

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

			rT := r
			rT.Transpose()
			var orth T
			orth.AssignMul(&rT, &r)
			if !mat4ApproxEqual(&orth, &Ident, EPSILON) {
				t.Errorf("%s: R^T*R = %v, want Ident", tt.name, orth)
			}

			if det := r.Determinant3x3(); math.Abs(det-1) > EPSILON {
				t.Errorf("%s: det3x3(R) = %v, want 1", tt.name, det)
			}
		})
	}
}

func TestQuaternionRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		q      quaternion.T
		branch string
	}{
		{"trace positive", quaternion.FromAxisAngle(&vec3.T{1, 2, 3}, math.Pi/3), "tr"},
		{"180 deg X", quaternion.FromXAxisAngle(math.Pi), "x"},
		{"180 deg Y", quaternion.FromYAxisAngle(math.Pi), "y"},
		{"180 deg Z", quaternion.FromZAxisAngle(math.Pi), "z"},
		{"tilted X dominant", quaternion.FromAxisAngle(&vec3.T{3, 1, 1}, 0.85*math.Pi), "x"},
		{"tilted Y dominant", quaternion.FromAxisAngle(&vec3.T{1, 3, 1}, 0.85*math.Pi), "y"},
		{"tilted Z dominant", quaternion.FromAxisAngle(&vec3.T{1, 1, 3}, 0.85*math.Pi), "z"},
	}

	sample := vec3.T{1.5, -2.25, 0.75}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.q.Normalized()
			var m T
			m.AssignQuaternion(&q)

			tr := m.Trace3()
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

			fromMat := m.MulVec3(&sample)
			fromQuat := q.RotatedVec3(&sample)
			if !fromMat.PracticallyEquals(&fromQuat, EPSILON) {
				t.Errorf("M*v = %v != q.RotatedVec3(v) = %v", fromMat, fromQuat)
			}

			q2 := m.Quaternion()
			if dot := math.Abs(quaternion.Dot(&q, &q2)); math.Abs(dot-1) > EPSILON {
				t.Errorf("|dot(q, q2)| = %v, want 1 (q=%v, q2=%v)", dot, q, q2)
			}
			var m2 T
			m2.AssignQuaternion(&q2)
			if !mat4ApproxEqual(&m, &m2, EPSILON) {
				t.Errorf("reconstructed matrix differs: got %v, want %v", m2, m)
			}
		})
	}
}

func TestEulerRotationRoundTrip(t *testing.T) {
	halfPi := math.Pi / 2

	tests := []struct {
		name       string
		h, p, r    float64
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

			if !mat4ApproxEqual(&m, &m2, EPSILON) {
				t.Errorf("reconstructed matrix differs: got %v, want %v", m2, m)
			}
			if !tt.gimbalLock {
				if math.Abs(h2-tt.h) > EPSILON || math.Abs(p2-tt.p) > EPSILON || math.Abs(r2-tt.r) > EPSILON {
					t.Errorf("extracted (%v, %v, %v), want (%v, %v, %v)", h2, p2, r2, tt.h, tt.p, tt.r)
				}
			}
		})
	}

	// Floating-point overshoot beyond [-1, 1] in mat[1][2] must clamp instead of returning NaN.
	for _, sinP := range []float64{1.0001, -1.0001} {
		m := Ident
		m[1][2] = sinP
		h, p, r := m.ExtractEulerAngles()
		if math.IsNaN(h) || math.IsNaN(p) || math.IsNaN(r) {
			t.Errorf("ExtractEulerAngles() with mat[1][2]=%v returned NaN: (%v, %v, %v)", sinP, h, p, r)
		}
	}
}

func TestOpenGLProjections(t *testing.T) {
	t.Run("AssignPerspective", func(t *testing.T) {
		fovy := math.Pi / 2
		aspect := 1.5
		znear, zfar := 2.0, 10.0
		var p T
		p.AssignPerspective(fovy, aspect, znear, zfar)

		tanHalf := math.Tan(fovy / 2)
		nearY := znear * tanHalf
		nearX := nearY * aspect
		farY := zfar * tanHalf
		farX := farY * aspect

		cases := []struct {
			in, want vec3.T
		}{
			{vec3.T{0, 0, -znear}, vec3.T{0, 0, -1}},
			{vec3.T{0, 0, -zfar}, vec3.T{0, 0, 1}},
			{vec3.T{-nearX, -nearY, -znear}, vec3.T{-1, -1, -1}},
			{vec3.T{nearX, nearY, -znear}, vec3.T{1, 1, -1}},
			{vec3.T{-farX, -farY, -zfar}, vec3.T{-1, -1, 1}},
			{vec3.T{farX, farY, -zfar}, vec3.T{1, 1, 1}},
		}
		for _, c := range cases {
			if got := p.MulVec3(&c.in); !got.PracticallyEquals(&c.want, EPSILON) {
				t.Errorf("Perspective(%v) = %v, want %v", c.in, got, c.want)
			}
		}
	})

	t.Run("AssignFrustum", func(t *testing.T) {
		left, right := -1.0, 3.0
		bottom, top := -2.0, 4.0
		znear, zfar := 2.0, 10.0
		var p T
		p.AssignFrustum(left, right, bottom, top, znear, zfar)

		scale := zfar / znear
		cases := []struct {
			in, want vec3.T
		}{
			{vec3.T{left, bottom, -znear}, vec3.T{-1, -1, -1}},
			{vec3.T{right, top, -znear}, vec3.T{1, 1, -1}},
			{vec3.T{left * scale, bottom * scale, -zfar}, vec3.T{-1, -1, 1}},
			{vec3.T{right * scale, top * scale, -zfar}, vec3.T{1, 1, 1}},
		}
		for _, c := range cases {
			if got := p.MulVec3(&c.in); !got.PracticallyEquals(&c.want, EPSILON) {
				t.Errorf("Frustum(%v) = %v, want %v", c.in, got, c.want)
			}
		}
	})

	t.Run("AssignOrthogonalProjection", func(t *testing.T) {
		left, right := -2.0, 6.0
		bottom, top := -3.0, 5.0
		znear, zfar := 1.0, 9.0
		var p T
		p.AssignOrthogonalProjection(left, right, bottom, top, znear, zfar)

		cases := []struct {
			in, want vec3.T
		}{
			{vec3.T{left, bottom, -znear}, vec3.T{-1, -1, -1}},
			{vec3.T{right, top, -znear}, vec3.T{1, 1, -1}},
			{vec3.T{left, bottom, -zfar}, vec3.T{-1, -1, 1}},
			{vec3.T{right, top, -zfar}, vec3.T{1, 1, 1}},
		}
		for _, c := range cases {
			if got := p.MulVec3(&c.in); !got.PracticallyEquals(&c.want, EPSILON) {
				t.Errorf("Ortho(%v) = %v, want %v", c.in, got, c.want)
			}
		}
	})
}

func TestMulVec3VsMulVec3WVsMulVec4(t *testing.T) {
	// Matrix with non-trivial translation and perspective row (w != 1).
	m := T{
		vec4.T{2, 0, 0, 0},
		vec4.T{0, 3, 0, 0},
		vec4.T{0, 0, 4, 1},
		vec4.T{10, 20, 30, 1},
	}
	v := vec3.T{1, 2, 3}
	v4 := vec4.T{1, 2, 3, 1}

	// MulVec4 computes M * (1, 2, 3, 1) = (12, 26, 42, 4) without dividing by w.
	got4 := m.MulVec4(&v4)
	want4 := vec4.T{12, 26, 42, 4}
	for i := 0; i < 4; i++ {
		if math.Abs(got4[i]-want4[i]) > EPSILON {
			t.Errorf("MulVec4 = %v, want %v", got4, want4)
			break
		}
	}

	// MulVec3 performs the perspective divide by w = 4.
	got3 := m.MulVec3(&v)
	want3 := vec3.T{3, 6.5, 10.5}
	if !got3.PracticallyEquals(&want3, EPSILON) {
		t.Errorf("MulVec3 = %v, want %v", got3, want3)
	}

	// MulVec3W(v, 1) applies translation without dividing by w.
	got3W1 := m.MulVec3W(&v, 1)
	want3W1 := vec3.T{12, 26, 42}
	if !got3W1.PracticallyEquals(&want3W1, EPSILON) {
		t.Errorf("MulVec3W(v, 1) = %v, want %v", got3W1, want3W1)
	}

	// MulVec3W(v, 0) treats v as a direction vector (ignores translation, no w divide).
	got3W0 := m.MulVec3W(&v, 0)
	want3W0 := vec3.T{2, 6, 12}
	if !got3W0.PracticallyEquals(&want3W0, EPSILON) {
		t.Errorf("MulVec3W(v, 0) = %v, want %v", got3W0, want3W0)
	}
}
