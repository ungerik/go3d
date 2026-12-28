package mat2

import (
	"math"
	"testing"

	"github.com/ungerik/go3d/generic"
	"github.com/ungerik/go3d/vec2"
)

const EPSILON = 0.0001

// Some matrices used in multiple tests.
var (
	invertableMatrix1    = T{vec2.T{4, -2}, vec2.T{8, -3}}
	invertedMatrix1      = T{vec2.T{-3.0 / 4.0, 1.0 / 2.0}, vec2.T{-2, 1}}
	nonInvertableMatrix1 = T{vec2.T{1, 1}, vec2.T{1, 1}}
	nonInvertableMatrix2 = T{vec2.T{2, 0}, vec2.T{1, 0}}

	row123Changed, _ = Parse("3 1   2 5")
)

func TestT_Transposed(t *testing.T) {
	matrix := T{
		vec2.T{1, 2},
		vec2.T{3, 4},
	}
	expectedMatrix := T{
		vec2.T{1, 3},
		vec2.T{2, 4},
	}

	transposedMatrix := matrix.Transposed()

	if transposedMatrix != expectedMatrix {
		t.Errorf("matrix trasnposed wrong: %v --> %v", matrix, transposedMatrix)
	}
}

func TestT_Transpose(t *testing.T) {
	matrix := T{
		vec2.T{10, 20},
		vec2.T{30, 40},
	}

	expectedMatrix := T{
		vec2.T{10, 30},
		vec2.T{20, 40},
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
	if det := detTwo.Determinant(); det != (2*1 - 0*0) {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_3(t *testing.T) {
	scale2 := Ident.Scaled(2)
	if det := scale2.Determinant(); det != (2*2 - 0*0) {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_4(t *testing.T) {
	row1changed, _ := Parse("3 0   2 2")
	if det := row1changed.Determinant(); det != (3*2 - 0*2) {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_5(t *testing.T) {
	row12changed, _ := Parse("3 1   2 5")
	if det := row12changed.Determinant(); det != (3*5 - 1*2) {
		t.Errorf("Wrong determinant: %f", det)
	}
}

func TestDeterminant_7(t *testing.T) {
	randomMatrix, err := Parse("0.43685 0.81673   0.16600 0.40608")
	randomMatrix.Transpose()
	if err != nil {
		t.Errorf("Could not parse random matrix: %v", err)
	}
	if det := randomMatrix.Determinant(); PracticallyEquals(det, 0.0418189) {
		t.Errorf("Wrong determinant for random sub 3x3 matrix: %f", det)
	}
}

func PracticallyEquals(value1 float32, value2 float32) bool {
	return math.Abs(float64(value1-value2)) > EPSILON
}

func TestDeterminant_6(t *testing.T) {
	row123changed := row123Changed
	if det := row123changed.Determinant(); det != (3*5 - 2*1) {
		t.Errorf("Wrong determinant for 3x3 matrix: %f", det)
	}
}

func TestDeterminant_1(t *testing.T) {
	detId := Ident.Determinant()
	if detId != 1 {
		t.Errorf("Wrong determinant for identity matrix: %f", detId)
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

func TestMulVec2(t *testing.T) {
	mat := T{
		vec2.T{1, 2},
		vec2.T{3, 4},
	}
	v := vec2.T{5, 6}
	expected := vec2.T{1*5 + 3*6, 2*5 + 4*6}

	if result := mat.MulVec2(&v); result != expected {
		t.Errorf("MulVec2: expected %v, got %v", expected, result)
	}

	mat.TransformVec2(&v)
	if v != expected {
		t.Errorf("TransformVec2: expected %v, got %v", expected, v)
	}
}

func TestAssignMul(t *testing.T) {
	a := T{
		vec2.T{1, 2},
		vec2.T{3, 4},
	}
	b := T{
		vec2.T{5, 6},
		vec2.T{7, 8},
	}
	expected := T{
		vec2.T{1*5 + 3*6, 2*5 + 4*6},
		vec2.T{1*7 + 3*8, 2*7 + 4*8},
	}

	var result T
	result.AssignMul(&a, &b)
	if result != expected {
		t.Errorf("AssignMul: expected %v, got %v", expected, result)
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
		{"within epsilon", T{vec2.T{0.00001, -0.00001}, vec2.T{0.00001, -0.00001}}, 0.0001, true},
		{"at epsilon boundary", T{vec2.T{0.0001, 0.0001}, vec2.T{0.0001, 0.0001}}, 0.0001, true},
		{"outside epsilon", T{vec2.T{0.001, 0}, vec2.T{0, 0}}, 0.0001, false},
		{"one element outside", T{vec2.T{0.00001, 0.00001}, vec2.T{0.001, 0.00001}}, 0.0001, false},
		{"negative outside epsilon", T{vec2.T{-0.001, 0}, vec2.T{0, 0}}, 0.0001, false},
		{"identity matrix", Ident, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mat.IsZeroEps(tt.epsilon); got != tt.want {
				t.Errorf("IsZeroEps() = %v, want %v for mat %v with epsilon %v", got, tt.want, tt.mat, tt.epsilon)
			}
		})
	}
}

func TestAssignMulAliasing(t *testing.T) {
	a := T{vec2.T{1, 2}, vec2.T{3, 4}}
	b := T{vec2.T{5, 6}, vec2.T{7, 8}}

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

func TestAlgebraicIdentities(t *testing.T) {
	a := T{vec2.T{4, -2}, vec2.T{8, -3}}
	b := T{vec2.T{3, 1}, vec2.T{2, 5}}

	invA, err := a.Inverted()
	if err != nil {
		t.Fatalf("Inverted() failed: %v", err)
	}

	// M * M^-1 == Ident and M^-1 * M == Ident
	var prod T
	prod.AssignMul(&a, &invA)
	if !prod.PracticallyEquals(&Ident, EPSILON) {
		t.Errorf("A * A^-1 = %v, want %v", prod, Ident)
	}
	prod.AssignMul(&invA, &a)
	if !prod.PracticallyEquals(&Ident, EPSILON) {
		t.Errorf("A^-1 * A = %v, want %v", prod, Ident)
	}

	// det(A * B) == det(A) * det(B)
	var ab T
	ab.AssignMul(&a, &b)
	detAB := ab.Determinant()
	detAdetB := a.Determinant() * b.Determinant()
	if math.Abs(float64(detAB-detAdetB)) > EPSILON {
		t.Errorf("det(A*B) = %v, want det(A)*det(B) = %v", detAB, detAdetB)
	}

	// (A * B)^T == B^T * A^T
	abT := ab.Transposed()
	aT := a.Transposed()
	bT := b.Transposed()
	var bTaT T
	bTaT.AssignMul(&bT, &aT)
	if !abT.PracticallyEquals(&bTaT, EPSILON) {
		t.Errorf("(A*B)^T = %v, want B^T*A^T = %v", abT, bTaT)
	}
}

func TestTraceAndScaling(t *testing.T) {
	m := T{vec2.T{3, 7}, vec2.T{-2, 5}}
	if got := m.Trace(); got != 8 {
		t.Errorf("Trace() = %v, want 8", got)
	}
	if got := m.Scaling(); got != (vec2.T{3, 5}) {
		t.Errorf("Scaling() = %v, want {3, 5}", got)
	}

	m.SetScaling(&vec2.T{9, -4})
	if got := m.Scaling(); got != (vec2.T{9, -4}) {
		t.Errorf("after SetScaling, Scaling() = %v, want {9, -4}", got)
	}
	if m[0][1] != 7 || m[1][0] != -2 {
		t.Errorf("SetScaling modified off-diagonal elements: %v", m)
	}
}

func TestArrayAndSliceColumnMajor(t *testing.T) {
	m := T{vec2.T{1, 2}, vec2.T{3, 4}}
	want := [4]float32{1, 2, 3, 4}

	if got := *m.Array(); got != want {
		t.Errorf("Array() = %v, want %v", got, want)
	}
	sl := m.Slice()
	if len(sl) != 4 {
		t.Fatalf("len(Slice()) = %d, want 4", len(sl))
	}
	for i, w := range want {
		if sl[i] != w {
			t.Errorf("Slice()[%d] = %v, want %v", i, sl[i], w)
		}
	}
}

// matrixStub is a generic.T with any number of columns and rows
// where every element is 10*col + row.
type matrixStub struct {
	generic.T
	cols, rows int
}

func (m matrixStub) Cols() int { return m.cols }

func (m matrixStub) Rows() int { return m.rows }

func (m matrixStub) Get(col, row int) float32 { return float32(10*col + row) }

func TestFrom(t *testing.T) {
	want := T{vec2.T{0, 1}, vec2.T{10, 11}}
	for _, size := range []int{2, 3, 4} {
		if got := From(matrixStub{cols: size, rows: size}); got != want {
			t.Errorf("From %dx%d matrix = %v, want %v", size, size, got, want)
		}
	}

	for _, m := range []matrixStub{{cols: 1, rows: 1}, {cols: 1, rows: 2}, {cols: 2, rows: 3}, {cols: 5, rows: 5}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("From %dx%d matrix did not panic", m.cols, m.rows)
				}
			}()
			From(m)
		}()
	}
}
