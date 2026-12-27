package mat2

import (
	"math"
	"testing"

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
