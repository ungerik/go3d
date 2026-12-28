// Package quaternion contains a float32 unit-quaternion type T and functions.
package quaternion

import (
	"fmt"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/internal/float32math"
	"github.com/ungerik/go3d/vec3"
	"github.com/ungerik/go3d/vec4"
)

var (
	// Zero holds a zero quaternion.
	Zero = T{}

	// Ident holds an ident quaternion.
	Ident = T{0, 0, 0, 1}
)

// T represents an orientation/rotation as a unit quaternion.
// See http://en.wikipedia.org/wiki/Quaternions_and_spatial_rotation
type T [4]float32

// FromAxisAngle returns a quaternion representing a rotation around an axis.
func FromAxisAngle(axis *vec3.T, angle float32) T {
	l := axis.Length()
	if l == 0 {
		return Ident
	}
	angle *= 0.5
	sinOverL := math.Sin(angle) / l
	return T{axis[0] * sinOverL, axis[1] * sinOverL, axis[2] * sinOverL, math.Cos(angle)}
}

// FromXAxisAngle returns a quaternion representing a rotation around the x axis.
func FromXAxisAngle(angle float32) T {
	angle *= 0.5
	return T{math.Sin(angle), 0, 0, math.Cos(angle)}
}

// FromYAxisAngle returns a quaternion representing a rotation around the y axis.
func FromYAxisAngle(angle float32) T {
	angle *= 0.5
	return T{0, math.Sin(angle), 0, math.Cos(angle)}
}

// FromZAxisAngle returns a quaternion representing a rotation around the z axis.
func FromZAxisAngle(angle float32) T {
	angle *= 0.5
	return T{0, 0, math.Sin(angle), math.Cos(angle)}
}

// FromEulerAngles returns a quaternion representing Euler angle(in radian) rotations.
func FromEulerAngles(yHead, xPitch, zRoll float32) T {
	qy := FromYAxisAngle(yHead)
	qx := FromXAxisAngle(xPitch)
	qz := FromZAxisAngle(zRoll)
	return Mul3(&qy, &qx, &qz)
}

// ToEulerAngles returns the euler angle(in radian) rotations of the quaternion.
func (quat *T) ToEulerAngles() (yHead, xPitch, zRoll float32) {
	z := quat.RotatedVec3(&vec3.T{0, 0, 1})
	yHead = math.Atan2(z[0], z[2])
	xPitch = -math.Atan2(z[1], float32math.Sqrt(z[0]*z[0]+z[2]*z[2]))

	quatNew := FromEulerAngles(yHead, xPitch, 0)

	x2 := quatNew.RotatedVec3(&vec3.T{1, 0, 0})
	x := quat.RotatedVec3(&vec3.T{1, 0, 0})
	r := vec3.Cross(&x, &x2)
	sin := vec3.Dot(&r, &z)
	cos := vec3.Dot(&x, &x2)
	zRoll = -math.Atan2(sin, cos)
	return
}

// FromVec4 converts a vec4.T into a quaternion.
func FromVec4(v *vec4.T) T {
	return T(*v)
}

// Vec4 converts the quaternion into a vec4.T.
func (quat *T) Vec4() vec4.T {
	return vec4.T(*quat)
}

// Parse parses T from a string. See also String()
func Parse(s string) (r T, err error) {
	_, err = fmt.Sscan(s, &r[0], &r[1], &r[2], &r[3])
	return r, err
}

// String formats T as string. See also Parse().
func (quat *T) String() string {
	return fmt.Sprint(quat[0], quat[1], quat[2], quat[3])
}

// AxisAngle extracts the rotation in form of an axis and a rotation angle.
func (quat *T) AxisAngle() (axis vec3.T, angle float32) {
	sin := float32math.Sqrt(quat[0]*quat[0] + quat[1]*quat[1] + quat[2]*quat[2])
	angle = math.Atan2(sin, quat[3]) * 2
	if sin < 0.0005 {
		return vec3.UnitX, angle
	}
	ooSin := 1 / sin
	axis[0] = quat[0] * ooSin
	axis[1] = quat[1] * ooSin
	axis[2] = quat[2] * ooSin

	return axis, angle
}

// Norm returns the norm value of the quaternion.
func (quat *T) Norm() float32 {
	return quat[0]*quat[0] + quat[1]*quat[1] + quat[2]*quat[2] + quat[3]*quat[3]
}

// Normalize normalizes to a unit quaternation.
// Uses the package Epsilon variable for numerical stability:
// - Quaternions with norm < Epsilon are considered zero and left unchanged
// - Quaternions with norm within Epsilon of 1.0 are considered already normalized
func (quat *T) Normalize() *T {
	norm := quat.Norm()
	if norm < Epsilon {
		// Quaternion is effectively zero
		return quat
	}
	if math.Abs(norm-1) < Epsilon {
		// Quaternion is already normalized
		return quat
	}
	ool := 1 / float32math.Sqrt(norm)
	quat[0] *= ool
	quat[1] *= ool
	quat[2] *= ool
	quat[3] *= ool
	return quat
}

// Normalized returns a copy normalized to a unit quaternation.
// Uses the package Epsilon variable for numerical stability. See Normalize() for details.
func (quat *T) Normalized() T {
	norm := quat.Norm()
	if norm < Epsilon {
		// Quaternion is effectively zero
		return *quat
	}
	if math.Abs(norm-1) < Epsilon {
		// Quaternion is already normalized
		return *quat
	}
	ool := 1 / float32math.Sqrt(norm)
	return T{
		quat[0] * ool,
		quat[1] * ool,
		quat[2] * ool,
		quat[3] * ool,
	}
}

// Negate negates the quaternion.
func (quat *T) Negate() *T {
	quat[0] = -quat[0]
	quat[1] = -quat[1]
	quat[2] = -quat[2]
	quat[3] = -quat[3]
	return quat
}

// Negated returns a negated copy of the quaternion.
func (quat *T) Negated() T {
	return T{-quat[0], -quat[1], -quat[2], -quat[3]}
}

// Invert inverts the quaternion.
func (quat *T) Invert() *T {
	quat[0] = -quat[0]
	quat[1] = -quat[1]
	quat[2] = -quat[2]
	return quat
}

// Inverted returns an inverted copy of the quaternion.
func (quat *T) Inverted() T {
	return T{-quat[0], -quat[1], -quat[2], quat[3]}
}

// SetShortestRotation negates the quaternion if it does not represent the shortest rotation from quat to the orientation of other.
// (there are two directions to rotate from the orientation of quat to the orientation of other)
// See IsShortestRotation()
func (quat *T) SetShortestRotation(other *T) *T {
	if !IsShortestRotation(quat, other) {
		quat.Negate()
	}
	return quat
}

// IsShortestRotation returns if the rotation from a to b is the shortest possible rotation.
// (there are two directions to rotate from the orientation of quat to the orientation of other)
// See T.SetShortestRotation
func IsShortestRotation(a, b *T) bool {
	return Dot(a, b) >= 0
}

// IsUnitQuat returns if the quaternion is within tolerance of the unit quaternion.
func (quat *T) IsUnitQuat(tolerance float32) bool {
	norm := quat.Norm()
	return norm >= (1.0-tolerance) && norm <= (1.0+tolerance)
}

// RotateVec3 rotates v by the rotation represented by the quaternion.
// using the algorithm mentioned here https://gamedev.stackexchange.com/questions/28395/rotating-vector3-by-a-quaternion
func (quat *T) RotateVec3(v *vec3.T) {
	u := vec3.T{quat[0], quat[1], quat[2]}
	s := quat[3]
	vt1 := u.Scaled(2 * vec3.Dot(&u, v))
	vt2 := v.Scaled(s*s - vec3.Dot(&u, &u))
	vt3 := vec3.Cross(&u, v)
	vt3 = vt3.Scaled(2 * s)
	v[0] = vt1[0] + vt2[0] + vt3[0]
	v[1] = vt1[1] + vt2[1] + vt3[1]
	v[2] = vt1[2] + vt2[2] + vt3[2]
}

// RotatedVec3 returns a rotated copy of v.
// using the algorithm mentioned here https://gamedev.stackexchange.com/questions/28395/rotating-vector3-by-a-quaternion
func (quat *T) RotatedVec3(v *vec3.T) vec3.T {
	u := vec3.T{quat[0], quat[1], quat[2]}
	s := quat[3]
	vt1 := u.Scaled(2 * vec3.Dot(&u, v))
	vt2 := v.Scaled(s*s - vec3.Dot(&u, &u))
	vt3 := vec3.Cross(&u, v)
	vt3 = vt3.Scaled(2 * s)
	return vec3.T{vt1[0] + vt2[0] + vt3[0], vt1[1] + vt2[1] + vt3[1], vt1[2] + vt2[2] + vt3[2]}
}

// Dot returns the dot product of two quaternions.
func Dot(a, b *T) float32 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3]
}

// MulRaw multiplies two quaternions without normalizing the result.
// Use this when you want to chain multiple quaternion operations and normalize once at the end:
//
//	q := quaternion.MulRaw(&a, &b)
//	q = quaternion.MulRaw(&q, &c)
//	q.Normalize()  // Normalize once at the end
//
// For most use cases, use Mul() instead which automatically normalizes.
func MulRaw(a, b *T) T {
	return T{
		a[3]*b[0] + a[0]*b[3] + a[1]*b[2] - a[2]*b[1],
		a[3]*b[1] + a[1]*b[3] + a[2]*b[0] - a[0]*b[2],
		a[3]*b[2] + a[2]*b[3] + a[0]*b[1] - a[1]*b[0],
		a[3]*b[3] - a[0]*b[0] - a[1]*b[1] - a[2]*b[2],
	}
}

// Mul multiplies two quaternions and normalizes the result.
// The result is guaranteed to be a unit quaternion suitable for rotations.
// For chaining multiple operations, consider using MulRaw() and normalizing once at the end.
func Mul(a, b *T) T {
	q := MulRaw(a, b)
	return q.Normalized()
}

// Mul3 multiplies three quaternions.
func Mul3(a, b, c *T) T {
	q := Mul(a, b)
	return Mul(&q, c)
}

// Mul4 multiplies four quaternions.
func Mul4(a, b, c, d *T) T {
	q := Mul(a, b)
	q = Mul(&q, c)
	return Mul(&q, d)
}

// Slerp returns the spherical linear interpolation quaternion between a and b at t in [0,1].
//
// Slerp always interpolates along the shortest arc. If the dot product of a and b
// is negative, it interpolates towards -b instead of b. -b represents the same
// rotation as b, but every component has the opposite sign, so in that case
// Slerp(a, b, 1) returns -b, not b. Compare the result with b as a rotation
// (for example by rotating a vector with both), not component by component.
//
// See http://en.wikipedia.org/wiki/Slerp
func Slerp(a, b *T, t float32) T {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3]

	// If the dot product is negative, negate b so interpolation takes the shortest path
	// and antipodal quaternions (q and -q) do not cancel to zero.
	bVal := *b
	if dot < 0 {
		dot = -dot
		bVal = T{-b[0], -b[1], -b[2], -b[3]}
	}

	// If quaternions are very close, use linear interpolation to avoid division by zero
	const threshold = 0.9995
	if dot > threshold {
		// Linear interpolation for close quaternions
		q := T{
			a[0]*(1-t) + bVal[0]*t,
			a[1]*(1-t) + bVal[1]*t,
			a[2]*(1-t) + bVal[2]*t,
			a[3]*(1-t) + bVal[3]*t,
		}
		return q.Normalized()
	}

	d := math.Acos(dot)
	sinD := math.Sin(d)
	ooSinD := 1 / sinD

	t1 := math.Sin(d*(1-t)) * ooSinD
	t2 := math.Sin(d*t) * ooSinD

	q := T{
		a[0]*t1 + bVal[0]*t2,
		a[1]*t1 + bVal[1]*t2,
		a[2]*t1 + bVal[2]*t2,
		a[3]*t1 + bVal[3]*t2,
	}

	return q.Normalized()
}

// rescaledVec3 returns vec multiplied by the power of two that brings
// its largest absolute component into the range [0.5, 1).
// A power of two adds no rounding errors.
func rescaledVec3(vec *vec3.T) vec3.T {
	_, exp := math.Frexp(max(math.Abs(vec[0]), math.Abs(vec[1]), math.Abs(vec[2])))
	return vec3.T{math.Ldexp(vec[0], -exp), math.Ldexp(vec[1], -exp), math.Ldexp(vec[2], -exp)}
}

// Vec3Diff returns the rotation quaternion from vector a to vector b.
func Vec3Diff(a, b *vec3.T) T {
	lenSqrA, lenSqrB := a.LengthSqr(), b.LengthSqr()
	if min(lenSqrA, lenSqrB) < 1e-15 || max(lenSqrA, lenSqrB) > 1e15 {
		// Only the directions matter, so rescale the vectors
		// to keep the products below from overflowing or underflowing.
		rescaledA, rescaledB := rescaledVec3(a), rescaledVec3(b)
		a, b = &rescaledA, &rescaledB
		lenSqrA, lenSqrB = a.LengthSqr(), b.LengthSqr()
	}
	normAB := float32math.Sqrt(lenSqrA * lenSqrB)
	if normAB == 0 {
		return Ident
	}
	dot := vec3.Dot(a, b)

	// Handle opposite vectors (dot product near -normAB)
	if dot < -0.999999*normAB {
		// Find an orthogonal axis
		axis := vec3.UnitX
		test := vec3.Cross(a, &axis)
		if test.LengthSqr() < 0.01*a.LengthSqr() {
			// a is parallel to UnitX, use UnitY instead
			axis = vec3.UnitY
			test = vec3.Cross(a, &axis)
		}
		l := test.Length()
		if l == 0 {
			return Ident
		}
		ool := 1 / l
		// 180 degree rotation around the orthogonal axis
		return T{test[0] * ool, test[1] * ool, test[2] * ool, 0}
	}

	cr := vec3.Cross(a, b)
	q := T{cr[0], cr[1], cr[2], normAB + dot}
	l := float32math.Sqrt(q.Norm())
	if l == 0 {
		return Ident
	}
	ool := 1 / l
	return T{q[0] * ool, q[1] * ool, q[2] * ool, q[3] * ool}
}
