package quaternion

import (
	"fmt"
	"math"
	"testing"

	"github.com/ungerik/go3d/float64/vec3"
)

// RotateVec3 rotates v by the rotation represented by the quaternion.
func rotateAndNormalizeVec3(quat *T, v *vec3.T) {
	qv := T{v[0], v[1], v[2], 0}
	inv := quat.Inverted()
	q := Mul3(quat, &qv, &inv)
	v[0] = q[0]
	v[1] = q[1]
	v[2] = q[2]
}

func TestQuaternionRotateVec3(t *testing.T) {
	eulerAngles := []vec3.T{
		{90, 20, 21},
		{-90, 0, 0},
		{28, 1043, -38},
	}
	vecs := []vec3.T{
		{2, 3, 4},
		{1, 3, -2},
		{-6, 2, 9},
	}
	for _, vec := range vecs {
		for _, eulerAngle := range eulerAngles {
			func() {
				q := FromEulerAngles(eulerAngle[1]*math.Pi/180.0, eulerAngle[0]*math.Pi/180.0, eulerAngle[2]*math.Pi/180.0)
				vec_r1 := vec
				vec_r2 := vec
				magSqr := vec_r1.LengthSqr()
				rotateAndNormalizeVec3(&q, &vec_r2)
				q.RotateVec3(&vec_r1)
				vecd := q.RotatedVec3(&vec)
				magSqr2 := vec_r1.LengthSqr()

				if !vecd.PracticallyEquals(&vec_r1, 0.000000000000001) {
					t.Logf("test case %v rotates %v failed - vector rotation: %+v, %+v\n", eulerAngle, vec, vecd, vec_r1)
					t.Fail()
				}

				angle := vec3.Angle(&vec_r1, &vec_r2)
				length := math.Abs(magSqr - magSqr2)

				if angle > 0.0000001 {
					t.Logf("test case %v rotates %v failed - angle difference to large\n", eulerAngle, vec)
					t.Logf("vectors: %+v, %+v\n", vec_r1, vec_r2)
					t.Logf("angle: %v\n", angle)
					t.Fail()
				}

				if length > 0.000000000001 {
					t.Logf("test case %v rotates %v failed - squared length difference to large\n", eulerAngle, vec)
					t.Logf("vectors: %+v %+v\n", vec_r1, vec_r2)
					t.Logf("squared lengths: %v, %v\n", magSqr, magSqr2)
					t.Fail()
				}
			}()
		}
	}
}

func TestToEulerAngles(t *testing.T) {
	specialValues := []float64{-5, -math.Pi, -2, -math.Pi / 2, 0, math.Pi / 2, 2.4, math.Pi, 3.9}
	for _, x := range specialValues {
		for _, y := range specialValues {
			for _, z := range specialValues {
				quat1 := FromEulerAngles(y, x, z)
				ry, rx, rz := quat1.ToEulerAngles()
				quat2 := FromEulerAngles(ry, rx, rz)
				// quat must be equivalent
				const e64 = 1e-14
				cond1 := math.Abs(quat1[0]-quat2[0]) < e64 && math.Abs(quat1[1]-quat2[1]) < e64 && math.Abs(quat1[2]-quat2[2]) < e64 && math.Abs(quat1[3]-quat2[3]) < e64
				cond2 := math.Abs(quat1[0]+quat2[0]) < e64 && math.Abs(quat1[1]+quat2[1]) < e64 && math.Abs(quat1[2]+quat2[2]) < e64 && math.Abs(quat1[3]+quat2[3]) < e64
				if !cond1 && !cond2 {
					fmt.Printf("test case %v, %v, %v failed\n", x, y, z)
					fmt.Printf("result is %v, %v, %v\n", rx, ry, rz)
					fmt.Printf("quat1 is %v\n", quat1)
					fmt.Printf("quat2 is %v\n", quat2)
					t.Fail()
				}
			}
		}
	}
}

func TestNormalizeEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		quat        T
		checkNorm   bool
	}{
		{"zero quaternion", T{0, 0, 0, 0}, false},
		{"tiny quaternion (below epsilon)", T{1e-16, 1e-16, 1e-16, 1e-16}, false},
		{"already normalized", T{1, 0, 0, 0}, true},
		{"nearly normalized positive deviation", T{1.00000000001, 0, 0, 0}, true},
		{"nearly normalized negative deviation", T{0.99999999999, 0, 0, 0}, true},
		{"nearly normalized mixed", T{0.5, 0.5, 0.5, 0.5}, true}, // sqrt(4*0.25) = 1
		{"needs normalization", T{2, 0, 0, 0}, true},
		{"needs normalization mixed", T{1, 1, 1, 1}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tt.quat
			originalNorm := original.Norm()
			result := tt.quat.Normalize()

			if result != &tt.quat {
				t.Errorf("Normalize() should return pointer to quat")
			}

			if tt.checkNorm {
				norm := tt.quat.Norm()
				// For unit quaternions, norm (squared magnitude) should be 1
				if math.Abs(norm-1.0) > 0.00001 {
					t.Errorf("After Normalize(), Norm() = %v, want 1.0 (original norm=%v)", norm, originalNorm)
				}
			}
		})
	}
}

func TestNormalizedEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		quat      T
		checkNorm bool
	}{
		{"zero quaternion", T{0, 0, 0, 0}, false},
		{"tiny quaternion", T{1e-16, 1e-16, 1e-16, 1e-16}, false},
		{"already normalized", T{1, 0, 0, 0}, true},
		{"needs normalization", T{2, 0, 0, 0}, true},
		{"needs normalization mixed", T{1, 1, 1, 1}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := tt.quat
			result := tt.quat.Normalized()

			if tt.quat != original {
				t.Errorf("Normalized() modified original quaternion")
			}

			if tt.checkNorm {
				norm := result.Norm()
				if math.Abs(norm-1.0) > 0.00001 {
					t.Errorf("Normalized().Norm() = %v, want 1.0", norm)
				}
			}
		})
	}
}

func TestSlerpShortestPathAndAntipodal(t *testing.T) {
	// Antipodal quaternions represent the identical rotation; Slerp must remain unit length and finite.
	q := FromAxisAngle(&vec3.UnitZ, math.Pi/4)
	negQ := q.Negated()
	expectedVec := q.RotatedVec3(&vec3.UnitX)
	for _, ratio := range []float64{0, 0.25, 0.5, 0.75, 1} {
		got := Slerp(&q, &negQ, ratio)
		if math.IsNaN(got[0]) || math.IsNaN(got[1]) || math.IsNaN(got[2]) || math.IsNaN(got[3]) {
			t.Fatalf("Slerp(q, -q, %v) returned NaN: %v", ratio, got)
		}
		if !got.IsUnitQuat(0.00001) {
			t.Fatalf("Slerp(q, -q, %v) = %v is not a unit quaternion (norm=%v)", ratio, got, got.Norm())
		}
		rotVec := got.RotatedVec3(&vec3.UnitX)
		if !rotVec.PracticallyEquals(&expectedVec, 0.00001) {
			t.Errorf("Slerp(q, -q, %v) rotated UnitX to %v, want %v", ratio, rotVec, expectedVec)
		}
	}

	// Opposite-hemisphere pair (dot < 0, outside linear threshold): must take the short 60 deg arc, not 300 deg.
	q1 := FromAxisAngle(&vec3.UnitZ, 0)
	q2Pos := FromAxisAngle(&vec3.UnitZ, math.Pi/3)
	q2 := q2Pos.Negated()
	mid := Slerp(&q1, &q2, 0.5)
	if !mid.IsUnitQuat(0.00001) {
		t.Fatalf("Slerp shortest-path midpoint is not unit length: %v", mid)
	}
	wantMidQ := FromAxisAngle(&vec3.UnitZ, math.Pi/6)
	wantMid := wantMidQ.RotatedVec3(&vec3.UnitX)
	gotMid := mid.RotatedVec3(&vec3.UnitX)
	if !gotMid.PracticallyEquals(&wantMid, 0.00001) {
		t.Errorf("Slerp took long arc: rotated UnitX = %v, want %v (30 deg)", gotMid, wantMid)
	}

	// Nearly antipodal pair (dot < -0.9995, inside linear threshold): must not cancel toward zero.
	qNearPos := FromAxisAngle(&vec3.UnitZ, 0.01)
	qNear := qNearPos.Negated()
	nearMid := Slerp(&q1, &qNear, 0.5)
	if !nearMid.IsUnitQuat(0.00001) {
		t.Fatalf("Slerp nearly-antipodal midpoint is not unit length: %v (norm=%v)", nearMid, nearMid.Norm())
	}
	wantNearQ := FromAxisAngle(&vec3.UnitZ, 0.005)
	wantNear := wantNearQ.RotatedVec3(&vec3.UnitX)
	gotNear := nearMid.RotatedVec3(&vec3.UnitX)
	if !gotNear.PracticallyEquals(&wantNear, 0.00001) {
		t.Errorf("Slerp nearly-antipodal rotated UnitX = %v, want %v", gotNear, wantNear)
	}
}

func TestSlerpEndpoints(t *testing.T) {
	// Slerp(a, b, 0) must return a and Slerp(a, b, 1) must return b,
	// except when dot(a, b) < 0: then Slerp takes the shortest arc
	// towards -b and returns -b at t=1 (the same rotation as b).
	// The cases cover both the slerp branch and the linear branch
	// used for nearly parallel quaternions (|dot| > 0.9995).
	a := Ident
	far := FromAxisAngle(&vec3.UnitZ, math.Pi/3)
	near := FromAxisAngle(&vec3.UnitZ, 0.01)
	tests := []struct {
		name  string
		b     T
		wantB T // expected result at t=1
	}{
		{name: "positive dot, slerp branch", b: far, wantB: far},
		{name: "positive dot, linear branch", b: near, wantB: near},
		{name: "negative dot, slerp branch", b: far.Negated(), wantB: far},
		{name: "negative dot, linear branch", b: near.Negated(), wantB: near},
	}
	const tolerance = 0.0001
	equal := func(x, y T) bool {
		for i := range x {
			if math.Abs(x[i]-y[i]) > tolerance {
				return false
			}
		}
		return true
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Slerp(&a, &tt.b, 0); !equal(got, a) {
				t.Errorf("Slerp(a, b, 0) = %v, want a = %v", got, a)
			}
			if got := Slerp(&a, &tt.b, 1); !equal(got, tt.wantB) {
				t.Errorf("Slerp(a, b, 1) = %v, want %v (b = %v)", got, tt.wantB, tt.b)
			}
		})
	}
}
