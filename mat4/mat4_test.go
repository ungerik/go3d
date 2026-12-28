package mat4

import (
	"testing"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/mat2"
	"github.com/ungerik/go3d/mat3"
	"github.com/ungerik/go3d/quaternion"
	"github.com/ungerik/go3d/vec2"
	"github.com/ungerik/go3d/vec3"
	"github.com/ungerik/go3d/vec4"
)

const EPSILON = 0.0001

// Some matrices used in multiple tests.
var (
	TEST_MATRIX1 = T{
		vec4.T{0.38016528, -0.0661157, -0.008264462, -0},
		vec4.T{-0.19834709, 0.33884296, -0.08264463, 0},
		vec4.T{0.11570247, -0.28099173, 0.21487603, -0},
		vec4.T{18.958677, -33.471073, 8.066115, 0.99999994},
	}

	TEST_MATRIX2 = T{
		vec4.T{23, -4, -0.5, -0},
		vec4.T{-12, 20.5, -5, 0},
		vec4.T{7, -17, 13, -0},
		vec4.T{1147, -2025, 488, 60.5},
	}

	ROW_123_CHANGED, _ = Parse("3 1 0.5 0 2 5 2 0 1 6 7 0 2 100 1 1")
)

func TestDeterminant(t *testing.T) {
	detId := Ident.Determinant()
	if detId != 1 {
		t.Errorf("Wrong determinant for identity matrix: %f", detId)
	}

	detTwo := Ident
	detTwo[0][0] = 2
	if det := detTwo.Determinant(); det != 2 {
		t.Errorf("Wrong determinant: %f", det)
	}

	scale2 := Ident.Scaled(2)
	if det := scale2.Determinant(); det != 2*2*2*1 {
		t.Errorf("Wrong determinant: %f", det)
	}

	row1changed, _ := Parse("3 0 0 0 2 2 0 0 1 0 2 0 2 0 0 1")
	if det := row1changed.Determinant(); det != 12 {
		t.Errorf("Wrong determinant: %f", det)
	}

	row12changed, _ := Parse("3 1 0 0 2 5 0 0 1 6 2 0 2 100 0 1")
	if det := row12changed.Determinant(); det != 26 {
		t.Errorf("Wrong determinant: %f", det)
	}

	row123changed := ROW_123_CHANGED
	if det := row123changed.Determinant3x3(); det != 60.500 {
		t.Errorf("Wrong determinant for 3x3 matrix: %f", det)
	}
	if det := row123changed.Determinant(); det != 60.500 {
		t.Errorf("Wrong determinant: %f", det)
	}
	randomMatrix, err := Parse("0.43685 0.81673 0.63721 0.23421 0.16600 0.40608 0.53479 0.43210 0.37328 0.36436 0.56356 0.66830 0.32475 0.14294 0.42137 0.98046")
	randomMatrix.Transpose() //transpose for easy comparability with octave output
	if err != nil {
		t.Errorf("Could not parse random matrix: %v", err)
	}
	if det := randomMatrix.Determinant3x3(); math.Abs(det-0.043437) > EPSILON {
		t.Errorf("Wrong determinant for random sub 3x3 matrix: %f", det)
	}

	if det := randomMatrix.Determinant(); math.Abs(det-0.012208) > EPSILON {
		t.Errorf("Wrong determinant for random matrix: %f", det)
	}
}

func TestMaskedBlock(t *testing.T) {
	m := ROW_123_CHANGED
	blocked_expected := mat3.T{vec3.T{5, 2, 0}, vec3.T{6, 7, 0}, vec3.T{100, 1, 1}}
	if blocked := m.maskedBlock(0, 0); *blocked != blocked_expected {
		t.Errorf("Did not block 0,0 correctly: %#v", blocked)
	}
}

func TestAdjugate(t *testing.T) {
	adj := ROW_123_CHANGED
	adj.Adjugate()
	// Computed in octave:
	adj_expected := T{vec4.T{23, -4, -0.5, -0}, vec4.T{-12, 20.5, -5, 0}, vec4.T{7, -17, 13, -0}, vec4.T{1147, -2025, 488, 60.5}}
	if adj != adj_expected {
		t.Errorf("Adjugate not computed correctly: %#v", adj)
	}
}

func TestInvert(t *testing.T) {
	inv := ROW_123_CHANGED
	inv.Invert()
	// Computed in octave:
	inv_expected := T{vec4.T{0.38016528, -0.0661157, -0.008264462, -0}, vec4.T{-0.19834709, 0.33884296, -0.08264463, 0}, vec4.T{0.11570247, -0.28099173, 0.21487603, -0}, vec4.T{18.958677, -33.471073, 8.066115, 0.99999994}}
	if inv != inv_expected {
		t.Errorf("Inverse not computed correctly: %#v", inv)
	}
}

func TestMultSimpleMatrices(t *testing.T) {
	m1 := T{vec4.T{1, 0, 0, 2},
		vec4.T{0, 1, 2, 0},
		vec4.T{0, 2, 1, 0},
		vec4.T{2, 0, 0, 1}}
	m2 := m1
	var mMult T
	mMult.AssignMul(&m1, &m2)
	t.Log(&m1)
	t.Log(&m2)
	m1.MultMatrix(&m2)
	if m1 != mMult {
		t.Errorf("Multiplication of matrices above failed, expected: \n%v \ngotten: \n%v", &mMult, &m1)
	}
}

func TestMultMatrixVsAssignMul(t *testing.T) {
	m1 := TEST_MATRIX1
	m2 := TEST_MATRIX2
	var mMult T
	mMult.AssignMul(&m1, &m2)
	t.Log(&m1)
	t.Log(&m2)
	m1.MultMatrix(&m2)
	if m1 != mMult {
		t.Errorf("Multiplication of matrices above failed, expected: \n%v \ngotten: \n%v", &mMult, &m1)
	}
}

func BenchmarkAssignMul(b *testing.B) {
	m1 := TEST_MATRIX1
	m2 := TEST_MATRIX2
	var mMult T
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mMult.AssignMul(&m1, &m2)
	}
}

func BenchmarkMultMatrix(b *testing.B) {
	m1 := TEST_MATRIX1
	m2 := TEST_MATRIX2
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m1.MultMatrix(&m2)
	}
}

func TestMulVec4vsTransformVec4(t *testing.T) {
	m1 := TEST_MATRIX1
	v := vec4.T{1, 1.5, 2, 2.5}
	v_1 := m1.MulVec4(&v)
	v_2 := m1.MulVec4(&v_1)

	m1.TransformVec4(&v)
	m1.TransformVec4(&v)

	if v_2 != v {
		t.Error(v_2, v)
	}

}

func BenchmarkMulVec4(b *testing.B) {
	m1 := TEST_MATRIX1
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vec4.T{1, 1.5, 2, 2.5}
		v_1 := m1.MulVec4(&v)
		m1.MulVec4(&v_1)
	}
}

func BenchmarkTransformVec4(b *testing.B) {
	m1 := TEST_MATRIX1
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vec4.T{1, 1.5, 2, 2.5}
		m1.TransformVec4(&v)
		m1.TransformVec4(&v)
	}
}

func (mat *T) TransformVec4_PassByValue(v vec4.T) (r vec4.T) {
	// Use intermediate variables to not alter further computations.
	x := mat[0][0]*v[0] + mat[1][0]*v[1] + mat[2][0]*v[2] + mat[3][0]*v[3]
	y := mat[0][1]*v[0] + mat[1][1]*v[1] + mat[2][1]*v[2] + mat[3][1]*v[3]
	z := mat[0][2]*v[0] + mat[1][2]*v[1] + mat[2][2]*v[2] + mat[3][2]*v[3]
	r[3] = mat[0][3]*v[0] + mat[1][3]*v[1] + mat[2][3]*v[2] + mat[3][3]*v[3]
	r[0] = x
	r[1] = y
	r[2] = z
	return r
}

func Vec4Add_PassByValue(a, b vec4.T) vec4.T {
	if a[3] == b[3] {
		return vec4.T{a[0] + b[0], a[1] + b[1], a[2] + b[2], 1}
	} else {
		a3 := a.Vec3DividedByW()
		b3 := b.Vec3DividedByW()
		return vec4.T{a3[0] + b3[0], a3[1] + b3[1], a3[2] + b3[2], 1}
	}
}

func BenchmarkMulAddVec4_PassByPointer(b *testing.B) {
	m1 := TEST_MATRIX1
	m2 := TEST_MATRIX2
	var v1 vec4.T
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vec4.T{1, 1.5, 2, 2.5}
		m1.TransformVec4(&v)
		m2.TransformVec4(&v)
		v = vec4.Add(&v, &v1)
		v = vec4.Add(&v, &v1)
	}
}

// Demonstrate that
func BenchmarkMulAddVec4_PassByValue(b *testing.B) {
	m1 := TEST_MATRIX1
	m2 := TEST_MATRIX2
	var v1 vec4.T
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vec4.T{1, 1.5, 2, 2.5}
		m1.TransformVec4_PassByValue(v)
		m2.TransformVec4_PassByValue(v)
		v = Vec4Add_PassByValue(v, v1)
		v = Vec4Add_PassByValue(v, v1)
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

func mat4ApproxEqual(a, b *T, eps float32) bool {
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
	a := TEST_MATRIX1
	b := TEST_MATRIX2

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

func TestMultMatrixAliasing(t *testing.T) {
	a := TEST_MATRIX1
	var wantAA T
	wantAA.AssignMul(&a, &a)

	got := a
	got.MultMatrix(&got)
	if !mat4ApproxEqual(&got, &wantAA, EPSILON) {
		t.Errorf("a.MultMatrix(&a) = %v, want %v", got, wantAA)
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
	for _, sinP := range []float32{1.0001, -1.0001} {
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
		fovy := float32(math.Pi / 2)
		aspect := float32(1.5)
		znear, zfar := float32(2), float32(10)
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
		left, right := float32(-1), float32(3)
		bottom, top := float32(-2), float32(4)
		znear, zfar := float32(2), float32(10)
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
		left, right := float32(-2), float32(6)
		bottom, top := float32(-3), float32(5)
		znear, zfar := float32(1), float32(9)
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
