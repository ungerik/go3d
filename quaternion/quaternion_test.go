package quaternion

import (
	"fmt"
	"testing"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/vec3"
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

				if !vecd.PracticallyEquals(&vec_r1, 0.000001) {
					t.Logf("test case %v rotates %v failed - vector rotation: %+v, %+v\n", eulerAngle, vec, vecd, vec_r1)
					t.Fail()
				}

				angle := vec3.Angle(&vec_r1, &vec_r2)
				length := math.Abs(magSqr - magSqr2)

				if angle > 0.001 {
					t.Logf("test case %v rotates %v failed - angle difference to large\n", eulerAngle, vec)
					t.Logf("vectors: %+v, %+v\n", vec_r1, vec_r2)
					t.Logf("angle: %v\n", angle)
					t.Fail()
				}

				if length > 0.0001 {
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
	specialValues := []float32{-5, -math.Pi, -2, -math.Pi / 2, 0, math.Pi / 2, 2.4, math.Pi, 3.9}
	for _, x := range specialValues {
		for _, y := range specialValues {
			for _, z := range specialValues {
				quat1 := FromEulerAngles(y, x, z)
				ry, rx, rz := quat1.ToEulerAngles()
				quat2 := FromEulerAngles(ry, rx, rz)
				// quat must be equivalent
				const e32 = 1e-6
				cond1 := math.Abs(quat1[0]-quat2[0]) < e32 && math.Abs(quat1[1]-quat2[1]) < e32 && math.Abs(quat1[2]-quat2[2]) < e32 && math.Abs(quat1[3]-quat2[3]) < e32
				cond2 := math.Abs(quat1[0]+quat2[0]) < e32 && math.Abs(quat1[1]+quat2[1]) < e32 && math.Abs(quat1[2]+quat2[2]) < e32 && math.Abs(quat1[3]+quat2[3]) < e32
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

func TestFromAxisAngle(t *testing.T) {
	tests := []struct {
		name  string
		axis  vec3.T
		angle float32
	}{
		{"X axis 90 degrees", vec3.T{1, 0, 0}, math.Pi / 2},
		{"Y axis 90 degrees", vec3.T{0, 1, 0}, math.Pi / 2},
		{"Z axis 90 degrees", vec3.T{0, 0, 1}, math.Pi / 2},
		{"X axis 180 degrees", vec3.T{1, 0, 0}, math.Pi},
		{"arbitrary axis", vec3.T{1, 1, 1}, math.Pi / 4},
		{"zero angle", vec3.T{1, 0, 0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := FromAxisAngle(&tt.axis, tt.angle)
			// Quaternion should be unit length
			if !q.IsUnitQuat(0.0001) {
				t.Errorf("FromAxisAngle produced non-unit quaternion: %v", q)
			}
			// Round-trip test
			axis, _ := q.AxisAngle()
			if tt.angle != 0 {
				normalizedAxis := tt.axis.Normalized()
				invertedAxis := axis.Inverted()
				if !(&axis).PracticallyEquals(&normalizedAxis, 0.001) && !(&invertedAxis).PracticallyEquals(&normalizedAxis, 0.001) {
					t.Errorf("AxisAngle() axis = %v, want %v (or negated)", axis, normalizedAxis)
				}
			}
		})
	}
}

func TestAxisAngle(t *testing.T) {
	want := vec3.T{1, 2, -2}
	want.Normalize()

	for _, wantAngle := range []float32{math.Pi / 4, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
		q := FromAxisAngle(&want, wantAngle)
		axis, angle := q.AxisAngle()
		if !axis.PracticallyEquals(&want, 0.001) || math.Abs(angle-wantAngle) > 0.001 {
			t.Errorf("AxisAngle() = %v, %v, want %v, %v", axis, angle, want, wantAngle)
		}
	}
}

func TestFromXYZAxisAngle(t *testing.T) {
	angle := float32(math.Pi / 3) // 60 degrees

	qx := FromXAxisAngle(angle)
	qy := FromYAxisAngle(angle)
	qz := FromZAxisAngle(angle)

	// All should be unit quaternions
	if !qx.IsUnitQuat(0.0001) {
		t.Errorf("FromXAxisAngle produced non-unit quaternion")
	}
	if !qy.IsUnitQuat(0.0001) {
		t.Errorf("FromYAxisAngle produced non-unit quaternion")
	}
	if !qz.IsUnitQuat(0.0001) {
		t.Errorf("FromZAxisAngle produced non-unit quaternion")
	}

	// Test that they match FromAxisAngle
	qxExpected := FromAxisAngle(&vec3.UnitX, angle)
	qyExpected := FromAxisAngle(&vec3.UnitY, angle)
	qzExpected := FromAxisAngle(&vec3.UnitZ, angle)

	if math.Abs(qx[0]-qxExpected[0]) > 0.0001 || math.Abs(qx[1]-qxExpected[1]) > 0.0001 ||
		math.Abs(qx[2]-qxExpected[2]) > 0.0001 || math.Abs(qx[3]-qxExpected[3]) > 0.0001 {
		t.Errorf("FromXAxisAngle() = %v, want %v", qx, qxExpected)
	}
	if math.Abs(qy[0]-qyExpected[0]) > 0.0001 || math.Abs(qy[1]-qyExpected[1]) > 0.0001 ||
		math.Abs(qy[2]-qyExpected[2]) > 0.0001 || math.Abs(qy[3]-qyExpected[3]) > 0.0001 {
		t.Errorf("FromYAxisAngle() = %v, want %v", qy, qyExpected)
	}
	if math.Abs(qz[0]-qzExpected[0]) > 0.0001 || math.Abs(qz[1]-qzExpected[1]) > 0.0001 ||
		math.Abs(qz[2]-qzExpected[2]) > 0.0001 || math.Abs(qz[3]-qzExpected[3]) > 0.0001 {
		t.Errorf("FromZAxisAngle() = %v, want %v", qz, qzExpected)
	}
}

func TestParseAndString(t *testing.T) {
	tests := []T{
		Ident,
		{0.5, 0.5, 0.5, 0.5},
		{1, 0, 0, 0},
		{0, 1, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.String(), func(t *testing.T) {
			str := tt.String()
			parsed, err := Parse(str)
			if err != nil {
				t.Errorf("Parse() error = %v", err)
				return
			}
			if math.Abs(parsed[0]-tt[0]) > 0.0001 || math.Abs(parsed[1]-tt[1]) > 0.0001 ||
				math.Abs(parsed[2]-tt[2]) > 0.0001 || math.Abs(parsed[3]-tt[3]) > 0.0001 {
				t.Errorf("Parse(String()) = %v, want %v", parsed, tt)
			}
		})
	}
}

func TestNormNormalizeNormalized(t *testing.T) {
	tests := []struct {
		name string
		quat T
		want float32 // Note: Norm returns squared magnitude
	}{
		{"identity", Ident, 1.0},
		{"unnormalized", T{1, 1, 1, 1}, 4.0}, // 1^2 + 1^2 + 1^2 + 1^2 = 4
		{"zero", Zero, 0.0},
		{"unit X", T{1, 0, 0, 0}, 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test Norm
			norm := tt.quat.Norm()
			if math.Abs(norm-tt.want) > 0.0001 {
				t.Errorf("Norm() = %v, want %v", norm, tt.want)
			}

			// Test Normalized (doesn't modify original)
			original := tt.quat
			normalized := tt.quat.Normalized()
			if tt.quat != original {
				t.Errorf("Normalized() modified original quaternion")
			}
			if tt.want != 0 {
				normNormalized := normalized.Norm()
				if math.Abs(normNormalized-1.0) > 0.0001 {
					t.Errorf("Normalized().Norm() = %v, want 1.0", normNormalized)
				}
			}

			// Test Normalize (modifies original)
			quat := tt.quat
			quat.Normalize()
			if tt.want != 0 {
				normAfter := quat.Norm()
				if math.Abs(normAfter-1.0) > 0.0001 {
					t.Errorf("After Normalize(), Norm() = %v, want 1.0", normAfter)
				}
			}
		})
	}
}

func TestNegateNegated(t *testing.T) {
	quat := T{0.5, 0.5, 0.5, 0.5}

	// Test Negated (doesn't modify original)
	original := quat
	negated := quat.Negated()
	if quat != original {
		t.Errorf("Negated() modified original quaternion")
	}
	expected := T{-0.5, -0.5, -0.5, -0.5}
	if negated != expected {
		t.Errorf("Negated() = %v, want %v", negated, expected)
	}

	// Test Negate (modifies original)
	quat.Negate()
	if quat != expected {
		t.Errorf("After Negate() = %v, want %v", quat, expected)
	}
}

func TestInvertInverted(t *testing.T) {
	quat := FromAxisAngle(&vec3.UnitZ, math.Pi/4)

	// Test Inverted (doesn't modify original)
	original := quat
	inverted := quat.Inverted()
	if quat != original {
		t.Errorf("Inverted() modified original quaternion")
	}

	// Multiplying quaternion by its inverse should give identity
	result := Mul(&quat, &inverted)
	if !result.IsUnitQuat(0.0001) {
		t.Errorf("q * q^-1 is not unit quaternion: %v", result)
	}
	// Should be close to identity (0,0,0,1) or (0,0,0,-1)
	if !(math.Abs(result[0]) < 0.0001 && math.Abs(result[1]) < 0.0001 &&
		math.Abs(result[2]) < 0.0001 && (math.Abs(result[3]-1) < 0.0001 || math.Abs(result[3]+1) < 0.0001)) {
		t.Errorf("q * q^-1 = %v, want close to identity", result)
	}

	// Test Invert (modifies original)
	quat.Invert()
	if math.Abs(quat[0]-inverted[0]) > 0.0001 || math.Abs(quat[1]-inverted[1]) > 0.0001 ||
		math.Abs(quat[2]-inverted[2]) > 0.0001 || math.Abs(quat[3]-inverted[3]) > 0.0001 {
		t.Errorf("Invert() = %v, want %v", quat, inverted)
	}
}

func TestIsUnitQuat(t *testing.T) {
	tests := []struct {
		name      string
		quat      T
		tolerance float32
		want      bool
	}{
		{"identity", Ident, 0.0001, true},
		{"normalized", T{0.5, 0.5, 0.5, 0.5}, 0.0001, true},
		{"unnormalized", T{1, 1, 1, 1}, 0.0001, false},
		{"slightly off", T{0.5, 0.5, 0.5, 0.501}, 0.01, true},
		{"slightly off strict", T{0.5, 0.5, 0.5, 0.501}, 0.0001, false},
		{"zero", Zero, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.quat.IsUnitQuat(tt.tolerance); got != tt.want {
				t.Errorf("IsUnitQuat() = %v, want %v (norm=%v)", got, tt.want, tt.quat.Norm())
			}
		})
	}
}

func TestDot(t *testing.T) {
	q1 := Ident
	q2 := T{0, 0, 0, -1} // Opposite identity
	q3 := T{1, 0, 0, 0}

	// Identity dot itself should be 1
	dot := Dot(&q1, &q1)
	if math.Abs(dot-1.0) > 0.0001 {
		t.Errorf("Dot(Ident, Ident) = %v, want 1.0", dot)
	}

	// Identity dot opposite should be -1
	dot = Dot(&q1, &q2)
	if math.Abs(dot-(-1.0)) > 0.0001 {
		t.Errorf("Dot(Ident, -Ident) = %v, want -1.0", dot)
	}

	// Orthogonal quaternions should have dot product 0
	dot = Dot(&q1, &q3)
	if math.Abs(dot) > 0.0001 {
		t.Errorf("Dot(Ident, UnitX quat) = %v, want 0.0", dot)
	}
}

func TestMulMul3Mul4(t *testing.T) {
	q1 := FromXAxisAngle(math.Pi / 4)
	q2 := FromYAxisAngle(math.Pi / 4)
	q3 := FromZAxisAngle(math.Pi / 4)
	q4 := Ident

	// Test Mul
	result12 := Mul(&q1, &q2)
	if !result12.IsUnitQuat(0.0001) {
		t.Errorf("Mul() produced non-unit quaternion")
	}

	// Test Mul3
	result123a := Mul3(&q1, &q2, &q3)
	result123b := Mul(&result12, &q3)
	if math.Abs(result123a[0]-result123b[0]) > 0.0001 || math.Abs(result123a[1]-result123b[1]) > 0.0001 ||
		math.Abs(result123a[2]-result123b[2]) > 0.0001 || math.Abs(result123a[3]-result123b[3]) > 0.0001 {
		t.Errorf("Mul3(q1,q2,q3) != Mul(Mul(q1,q2),q3)")
	}

	// Test Mul4
	result1234a := Mul4(&q1, &q2, &q3, &q4)
	result1234b := Mul(&result123a, &q4)
	if math.Abs(result1234a[0]-result1234b[0]) > 0.0001 || math.Abs(result1234a[1]-result1234b[1]) > 0.0001 ||
		math.Abs(result1234a[2]-result1234b[2]) > 0.0001 || math.Abs(result1234a[3]-result1234b[3]) > 0.0001 {
		t.Errorf("Mul4(q1,q2,q3,q4) != Mul(Mul3(q1,q2,q3),q4)")
	}

	// Multiplying by identity should not change quaternion
	resultIdent := Mul(&q1, &Ident)
	if math.Abs(resultIdent[0]-q1[0]) > 0.0001 || math.Abs(resultIdent[1]-q1[1]) > 0.0001 ||
		math.Abs(resultIdent[2]-q1[2]) > 0.0001 || math.Abs(resultIdent[3]-q1[3]) > 0.0001 {
		t.Errorf("Mul(q, Ident) = %v, want %v", resultIdent, q1)
	}
}

func TestSlerpEdgeCases(t *testing.T) {
	q1 := FromAxisAngle(&vec3.UnitZ, 0)
	q2 := FromAxisAngle(&vec3.UnitZ, math.Pi/2)

	// t=0 should return q1
	result := Slerp(&q1, &q2, 0)
	if math.Abs(result[0]-q1[0]) > 0.0001 || math.Abs(result[1]-q1[1]) > 0.0001 ||
		math.Abs(result[2]-q1[2]) > 0.0001 || math.Abs(result[3]-q1[3]) > 0.0001 {
		t.Errorf("Slerp(q1, q2, 0) = %v, want %v", result, q1)
	}

	// t=1 should return q2
	result = Slerp(&q1, &q2, 1)
	if math.Abs(result[0]-q2[0]) > 0.0001 || math.Abs(result[1]-q2[1]) > 0.0001 ||
		math.Abs(result[2]-q2[2]) > 0.0001 || math.Abs(result[3]-q2[3]) > 0.0001 {
		t.Errorf("Slerp(q1, q2, 1) = %v, want %v", result, q2)
	}

	// t=0.5 should be halfway
	result = Slerp(&q1, &q2, 0.5)
	if !result.IsUnitQuat(0.0001) {
		t.Errorf("Slerp() produced non-unit quaternion")
	}

	// Slerp with identical quaternions (tests linear interpolation fallback)
	result = Slerp(&q1, &q1, 0.5)
	if math.Abs(result[0]-q1[0]) > 0.0001 || math.Abs(result[1]-q1[1]) > 0.0001 ||
		math.Abs(result[2]-q1[2]) > 0.0001 || math.Abs(result[3]-q1[3]) > 0.0001 {
		t.Errorf("Slerp(q1, q1, 0.5) = %v, want %v", result, q1)
	}

	// Slerp with antipodal quaternions (q and -q represent the same rotation)
	q3 := q1.Negated()
	result = Slerp(&q1, &q3, 0.5)
	if !result.IsUnitQuat(0.0001) {
		t.Errorf("Slerp() with antipodal quaternions produced non-unit quaternion: %v (norm=%v)", result, result.Norm())
	}
}

func TestSlerpShortestPathAndAntipodal(t *testing.T) {
	// Antipodal quaternions represent the identical rotation; Slerp must remain unit length and finite.
	q := FromAxisAngle(&vec3.UnitZ, math.Pi/4)
	negQ := q.Negated()
	expectedVec := q.RotatedVec3(&vec3.UnitX)
	for _, ratio := range []float32{0, 0.25, 0.5, 0.75, 1} {
		got := Slerp(&q, &negQ, ratio)
		if math.IsNaN(got[0]) || math.IsNaN(got[1]) || math.IsNaN(got[2]) || math.IsNaN(got[3]) {
			t.Fatalf("Slerp(q, -q, %v) returned NaN: %v", ratio, got)
		}
		if !got.IsUnitQuat(0.0001) {
			t.Fatalf("Slerp(q, -q, %v) = %v is not a unit quaternion (norm=%v)", ratio, got, got.Norm())
		}
		rotVec := got.RotatedVec3(&vec3.UnitX)
		if !rotVec.PracticallyEquals(&expectedVec, 0.001) {
			t.Errorf("Slerp(q, -q, %v) rotated UnitX to %v, want %v", ratio, rotVec, expectedVec)
		}
	}

	// Opposite-hemisphere pair (dot < 0, outside linear threshold): must take the short 60 deg arc, not 300 deg.
	q1 := FromAxisAngle(&vec3.UnitZ, 0)
	q2Pos := FromAxisAngle(&vec3.UnitZ, math.Pi/3)
	q2 := q2Pos.Negated()
	mid := Slerp(&q1, &q2, 0.5)
	if !mid.IsUnitQuat(0.0001) {
		t.Fatalf("Slerp shortest-path midpoint is not unit length: %v", mid)
	}
	wantMidQ := FromAxisAngle(&vec3.UnitZ, math.Pi/6)
	wantMid := wantMidQ.RotatedVec3(&vec3.UnitX)
	gotMid := mid.RotatedVec3(&vec3.UnitX)
	if !gotMid.PracticallyEquals(&wantMid, 0.001) {
		t.Errorf("Slerp took long arc: rotated UnitX = %v, want %v (30 deg)", gotMid, wantMid)
	}

	// Nearly antipodal pair (dot < -0.9995, inside linear threshold): must not cancel toward zero.
	qNearPos := FromAxisAngle(&vec3.UnitZ, 0.01)
	qNear := qNearPos.Negated()
	nearMid := Slerp(&q1, &qNear, 0.5)
	if !nearMid.IsUnitQuat(0.0001) {
		t.Fatalf("Slerp nearly-antipodal midpoint is not unit length: %v (norm=%v)", nearMid, nearMid.Norm())
	}
	wantNearQ := FromAxisAngle(&vec3.UnitZ, 0.005)
	wantNear := wantNearQ.RotatedVec3(&vec3.UnitX)
	gotNear := nearMid.RotatedVec3(&vec3.UnitX)
	if !gotNear.PracticallyEquals(&wantNear, 0.001) {
		t.Errorf("Slerp nearly-antipodal rotated UnitX = %v, want %v", gotNear, wantNear)
	}
}

func TestVec3DiffEdgeCases(t *testing.T) {
	v1 := vec3.T{1, 0, 0}
	v2 := vec3.T{0, 1, 0}

	// 90 degree rotation
	quat := Vec3Diff(&v1, &v2)
	if !quat.IsUnitQuat(0.0001) {
		t.Errorf("Vec3Diff() produced non-unit quaternion")
	}

	// Apply rotation and check result
	result := quat.RotatedVec3(&v1)
	if !result.PracticallyEquals(&v2, 0.001) {
		t.Errorf("Vec3Diff(%v, %v) rotation produced %v, want %v", v1, v2, result, v2)
	}

	// Identical vectors
	quat = Vec3Diff(&v1, &v1)
	result = quat.RotatedVec3(&v1)
	if !result.PracticallyEquals(&v1, 0.001) {
		t.Errorf("Vec3Diff(v, v) should produce identity rotation")
	}

	// Opposite vectors (180 degree rotation)
	v3 := vec3.T{-1, 0, 0}
	quat = Vec3Diff(&v1, &v3)
	if !quat.IsUnitQuat(0.0001) {
		t.Errorf("Vec3Diff() with opposite vectors produced non-unit quaternion")
	}
	result = quat.RotatedVec3(&v1)
	if !result.PracticallyEquals(&v3, 0.01) {
		t.Errorf("Vec3Diff(%v, %v) rotation produced %v, want %v", v1, v3, result, v3)
	}
}

func TestSetShortestRotationAndIsShortestRotation(t *testing.T) {
	q1 := FromAxisAngle(&vec3.UnitZ, math.Pi/4)
	q2 := q1.Negated() // Represents same rotation but longer path

	// Initially they're not shortest rotation to each other
	if IsShortestRotation(&q1, &q2) {
		t.Errorf("Negated quaternions should not initially be shortest rotation")
	}

	// Set shortest rotation
	q2Copy := q2
	q2Copy.SetShortestRotation(&q1)

	// Now they should represent shortest rotation
	if !IsShortestRotation(&q1, &q2Copy) {
		t.Errorf("After SetShortestRotation(), IsShortestRotation() should be true")
	}

	// Dot product should be positive for shortest rotation
	dot := Dot(&q1, &q2Copy)
	if dot < 0 {
		t.Errorf("After SetShortestRotation(), dot product should be positive, got %v", dot)
	}
}

func TestNormalizeEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		quat      T
		checkNorm bool
	}{
		{"zero quaternion", T{0, 0, 0, 0}, false},
		{"tiny quaternion (below epsilon)", T{1e-10, 1e-10, 1e-10, 1e-10}, false},
		{"already normalized", T{1, 0, 0, 0}, true},
		{"nearly normalized positive deviation", T{1.0000001, 0, 0, 0}, true},
		{"nearly normalized negative deviation", T{0.9999999, 0, 0, 0}, true},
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
				if math.Abs(norm-1.0) > 0.001 {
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
		{"tiny quaternion", T{1e-10, 1e-10, 1e-10, 1e-10}, false},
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
				if math.Abs(norm-1.0) > 0.001 {
					t.Errorf("Normalized().Norm() = %v, want 1.0", norm)
				}
			}
		})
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

func TestFromAxisAngleNonUnitAndZero(t *testing.T) {
	// Non-unit axis must be normalized so the resulting angle is exact.
	nonUnit := vec3.T{1, 1, 1}
	wantAngle := float32(math.Pi / 4)
	q := FromAxisAngle(&nonUnit, wantAngle)
	if !q.IsUnitQuat(1e-5) {
		t.Fatalf("FromAxisAngle({1,1,1}, pi/4) not unit: %v (norm=%v)", q, q.Norm())
	}
	gotAxis, gotAngle := q.AxisAngle()
	wantAxis := nonUnit.Normalized()
	if !gotAxis.PracticallyEquals(&wantAxis, 1e-4) {
		t.Errorf("AxisAngle() axis = %v, want %v", gotAxis, wantAxis)
	}
	if math.Abs(gotAngle-wantAngle) > 1e-4 {
		t.Errorf("AxisAngle() angle = %v, want %v", gotAngle, wantAngle)
	}

	// Zero axis must return Ident.
	zeroAxis := vec3.T{0, 0, 0}
	if got := FromAxisAngle(&zeroAxis, math.Pi/2); got != Ident {
		t.Errorf("FromAxisAngle(Zero, pi/2) = %v, want Ident %v", got, Ident)
	}
}

func TestAxisAngleOvershootAndSmallAngle(t *testing.T) {
	// Floating-point overshoot (w > 1) must not produce NaN.
	overshoot := T{0, 0, 0, 1.00001}
	axis, angle := overshoot.AxisAngle()
	if math.IsNaN(angle) || math.IsNaN(axis[0]) || math.IsNaN(axis[1]) || math.IsNaN(axis[2]) {
		t.Fatalf("AxisAngle() on w=1.00001 returned NaN: axis=%v, angle=%v", axis, angle)
	}
	if math.Abs(axis.Length()-1) > 1e-4 {
		t.Errorf("AxisAngle() on w=1.00001 returned non-unit axis %v (len=%v)", axis, axis.Length())
	}
	if math.Abs(angle) > 1e-4 {
		t.Errorf("AxisAngle() on w=1.00001 angle = %v, want ~0", angle)
	}

	// Identity and tiny angles must return a valid unit axis and finite angle.
	for _, tc := range []struct {
		name      string
		q         T
		wantAngle float32
	}{
		{"identity", Ident, 0},
		{"small angle", FromAxisAngle(&vec3.UnitY, 1e-4), 1e-4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, ang := tc.q.AxisAngle()
			if math.IsNaN(ang) || math.IsNaN(a[0]) || math.IsNaN(a[1]) || math.IsNaN(a[2]) {
				t.Fatalf("AxisAngle() returned NaN: axis=%v, angle=%v", a, ang)
			}
			if math.Abs(a.Length()-1) > 1e-4 {
				t.Errorf("AxisAngle() axis = %v is not unit length (len=%v)", a, a.Length())
			}
			if math.Abs(ang-tc.wantAngle) > 1e-4 {
				t.Errorf("AxisAngle() angle = %v, want %v", ang, tc.wantAngle)
			}
		})
	}
}

func TestVec3DiffNonUnitAndZero(t *testing.T) {
	// Non-unit orthogonal vectors: {2,0,0} -> {0,2,0} is an exact 90-degree rotation around +Z.
	a := vec3.T{2, 0, 0}
	b := vec3.T{0, 2, 0}
	q := Vec3Diff(&a, &b)
	if !q.IsUnitQuat(1e-5) {
		t.Fatalf("Vec3Diff({2,0,0}, {0,2,0}) not unit: %v", q)
	}
	axis, angle := q.AxisAngle()
	if !axis.PracticallyEquals(&vec3.UnitZ, 1e-4) || math.Abs(angle-math.Pi/2) > 1e-4 {
		t.Errorf("Vec3Diff({2,0,0}, {0,2,0}) axis=%v angle=%v, want %v, pi/2", axis, angle, vec3.UnitZ)
	}
	if rot := q.RotatedVec3(&a); !rot.PracticallyEquals(&b, 1e-4) {
		t.Errorf("RotatedVec3(%v) = %v, want %v", a, rot, b)
	}

	// Non-unit opposite vectors: {3,0,0} -> {-5,0,0} is an exact 180-degree rotation.
	oppA := vec3.T{3, 0, 0}
	oppB := vec3.T{-5, 0, 0}
	qOpp := Vec3Diff(&oppA, &oppB)
	if !qOpp.IsUnitQuat(1e-5) {
		t.Fatalf("Vec3Diff({3,0,0}, {-5,0,0}) not unit: %v", qOpp)
	}
	_, oppAngle := qOpp.AxisAngle()
	if math.Abs(oppAngle-math.Pi) > 1e-4 {
		t.Errorf("Vec3Diff({3,0,0}, {-5,0,0}) angle = %v, want pi", oppAngle)
	}
	wantNegX := vec3.T{-1, 0, 0}
	if rot := qOpp.RotatedVec3(&vec3.UnitX); !rot.PracticallyEquals(&wantNegX, 1e-4) {
		t.Errorf("180-deg rotation of UnitX = %v, want %v", rot, wantNegX)
	}

	// Parallel non-unit vectors must return Ident.
	parA := vec3.T{2, 4, 6}
	parB := vec3.T{1, 2, 3}
	if got := Vec3Diff(&parA, &parB); got != Ident {
		t.Errorf("Vec3Diff parallel non-unit = %v, want Ident %v", got, Ident)
	}

	// Zero vectors must return Ident.
	zero := vec3.T{0, 0, 0}
	if got := Vec3Diff(&zero, &parA); got != Ident {
		t.Errorf("Vec3Diff(Zero, v) = %v, want Ident %v", got, Ident)
	}
	if got := Vec3Diff(&parA, &zero); got != Ident {
		t.Errorf("Vec3Diff(v, Zero) = %v, want Ident %v", got, Ident)
	}
	if got := Vec3Diff(&zero, &zero); got != Ident {
		t.Errorf("Vec3Diff(Zero, Zero) = %v, want Ident %v", got, Ident)
	}
}

func TestSlerpMidpointAndNearlyParallel(t *testing.T) {
	// Midpoint of a 90-degree rotation around Z must be 45 degrees around Z.
	q0 := Ident
	q1 := FromAxisAngle(&vec3.UnitZ, math.Pi/2)
	mid := Slerp(&q0, &q1, 0.5)
	axis, angle := mid.AxisAngle()
	if !axis.PracticallyEquals(&vec3.UnitZ, 1e-4) || math.Abs(angle-math.Pi/4) > 1e-4 {
		t.Errorf("Slerp midpoint axis=%v angle=%v, want UnitZ, pi/4", axis, angle)
	}

	// Nearly parallel quaternions (linear fallback path) must remain unit and hit exact midpoint.
	smallAngle := float32(0.002)
	qNear := FromAxisAngle(&vec3.UnitX, smallAngle)
	nearMid := Slerp(&q0, &qNear, 0.5)
	if !nearMid.IsUnitQuat(1e-5) {
		t.Fatalf("Slerp nearly-parallel midpoint not unit: %v", nearMid)
	}
	nearAxis, nearAngle := nearMid.AxisAngle()
	if !nearAxis.PracticallyEquals(&vec3.UnitX, 1e-3) || math.Abs(nearAngle-smallAngle/2) > 1e-4 {
		t.Errorf("Slerp nearly-parallel midpoint axis=%v angle=%v, want UnitX, %v", nearAxis, nearAngle, smallAngle/2)
	}
}

func TestHamiltonProductAndConjugate(t *testing.T) {
	qi := T{1, 0, 0, 0}
	qj := T{0, 1, 0, 0}
	qk := T{0, 0, 1, 0}
	negIdent := T{0, 0, 0, -1}
	negK := T{0, 0, -1, 0}

	// Fundamental Hamilton basis products: i*j=k, j*k=i, k*i=j, j*i=-k, i*i=-1.
	if got := MulRaw(&qi, &qj); got != qk {
		t.Errorf("MulRaw(i, j) = %v, want k %v", got, qk)
	}
	if got := MulRaw(&qj, &qk); got != qi {
		t.Errorf("MulRaw(j, k) = %v, want i %v", got, qi)
	}
	if got := MulRaw(&qk, &qi); got != qj {
		t.Errorf("MulRaw(k, i) = %v, want j %v", got, qj)
	}
	if got := MulRaw(&qj, &qi); got != negK {
		t.Errorf("MulRaw(j, i) = %v, want -k %v", got, negK)
	}
	if got := MulRaw(&qi, &qi); got != negIdent {
		t.Errorf("MulRaw(i, i) = %v, want -1 %v", got, negIdent)
	}

	// MulRaw does not normalize while Mul does.
	scaled := T{2, 0, 0, 0}
	if got := MulRaw(&scaled, &qj); got != (T{0, 0, 2, 0}) {
		t.Errorf("MulRaw(2i, j) = %v, want 2k", got)
	}
	if got := Mul(&scaled, &qj); got != qk {
		t.Errorf("Mul(2i, j) = %v, want unit k %v", got, qk)
	}

	// Invert/Inverted computes the conjugate {-x, -y, -z, w}.
	q := FromAxisAngle(&vec3.T{1, 2, 3}, math.Pi/3)
	conj := q.Inverted()
	wantConj := T{-q[0], -q[1], -q[2], q[3]}
	if conj != wantConj {
		t.Errorf("Inverted() = %v, want conjugate %v", conj, wantConj)
	}
	prod := MulRaw(&q, &conj)
	for i := range prod {
		if math.Abs(prod[i]-Ident[i]) > 1e-5 {
			t.Errorf("MulRaw(q, q.Inverted()) = %v, want Ident %v", prod, Ident)
			break
		}
	}
	qCopy := q
	qCopy.Invert()
	if qCopy != wantConj {
		t.Errorf("Invert() = %v, want conjugate %v", qCopy, wantConj)
	}
}

func TestVec3DiffExtremeLengths(t *testing.T) {
	const eps = 1e-6
	lengths := []float32{1e-40, 1e-12, 1, 1e10, 1e38}
	for _, lengthA := range lengths {
		for _, lengthB := range lengths {
			a := vec3.T{lengthA, 0, 0}
			for _, want := range []vec3.T{
				{1, 0, 0},
				{0, 1, 0},
				{0, 0.6, -0.8},
				{-0.6, 0.8, 0},
				{-1, 0, 0},
			} {
				b := want.Scaled(lengthB)
				q := Vec3Diff(&a, &b)
				got := q.RotatedVec3(&vec3.UnitX)
				// Tiny lengths are subnormal numbers with fewer digits
				allowed := float32(eps)
				if lengthB == 1e-40 {
					allowed = 1e-4
				}
				if !got.PracticallyEquals(&want, allowed) {
					t.Errorf("Vec3Diff(%v, %v) rotates UnitX to %v, want %v", a, b, got, want)
				}
			}
			if got := Vec3Diff(&a, &vec3.T{}); got != Ident {
				t.Errorf("Vec3Diff(%v, zero) = %v, want Ident", a, got)
			}
		}
	}
}

// TestVec3DiffScalingKeepsPrecision checks that the result for almost
// opposite vectors does not depend on their lengths.
func TestVec3DiffScalingKeepsPrecision(t *testing.T) {
	a, b := vec3.T{1, 0, 0}, vec3.T{-100, 0.14189, 0}
	want := Vec3Diff(&a, &b)
	for _, exp := range []int{-100, -40, 40, 100} {
		scaledA := a.Scaled(math.Ldexp(1, exp))
		for _, v := range []*vec3.T{&a, &scaledA} {
			if got := Vec3Diff(v, &b); got != want {
				t.Errorf("Vec3Diff(%v, %v) = %v, want %v", v, b, got, want)
			}
		}
	}
}
