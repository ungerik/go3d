// Package hermit3 contains a float32 type T and functions for 3D cubic hermit splines.
// See: http://en.wikipedia.org/wiki/Cubic_Hermite_spline
package hermit

import (
	"fmt"
	"github.com/ungerik/go3d/vec3"
)

// PointTangent contains a point and a tangent at that point.
// This is a helper sub-struct for T.
type PointTangent struct {
	Point   vec3.T
	Tangent vec3.T
}

// T holds the data to define a hermit spline.
type T struct {
	A PointTangent
	B PointTangent
}

// Parse parses T from a string. See also String()
func Parse(s string) (r T, err error) {
	_, err = fmt.Sscan(s,
		&r.A.Point[0], &r.A.Point[1], &r.A.Point[2],
		&r.A.Tangent[0], &r.A.Tangent[1], &r.A.Tangent[2],
		&r.B.Point[0], &r.B.Point[1], &r.B.Point[2],
		&r.B.Tangent[0], &r.B.Tangent[1], &r.B.Tangent[2],
	)
	return r, err
}

// String formats T as string. See also Parse().
func (herm *T) String() string {
	return fmt.Sprintf("%s %s %s %s",
		herm.A.Point.String(), herm.A.Tangent.String(),
		herm.B.Point.String(), herm.B.Tangent.String(),
	)
}

// Point returns a point on a hermit spline at t (0,1).
func (herm *T) Point(t float32) vec3.T {
	return Point(&herm.A.Point, &herm.A.Tangent, &herm.B.Point, &herm.B.Tangent, t)
}

// Tangent returns a tangent on a hermit spline at t (0,1).
func (herm *T) Tangent(t float32) vec3.T {
	return Tangent(&herm.A.Point, &herm.A.Tangent, &herm.B.Point, &herm.B.Tangent, t)
}

// Length returns the length of a hermit spline from A.Point to t (0,1).
func (herm *T) Length(t float32) float32 {
	return Length(&herm.A.Point, &herm.A.Tangent, &herm.B.Point, &herm.B.Tangent, t)
}

// Point returns a point on a hermit spline at t (0,1).
func Point(pointA, tangentA, pointB, tangentB *vec3.T, t float32) vec3.T {
	t2 := t * t
	t3 := t2 * t

	f := 2*t3 - 3*t2 + 1
	result := pointA.Scaled(f)

	f = t3 - 2*t2 + t
	tAf := tangentA.Scaled(f)
	result.Add(&tAf)

	f = t3 - t2
	tBf := tangentB.Scaled(f)
	result.Add(&tBf)

	f = -2*t3 + 3*t2
	pAf := pointB.Scaled(f)
	result.Add(&pAf)

	return result
}

// Tangent returns a tangent on a hermit spline at t (0,1).
func Tangent(pointA, tangentA, pointB, tangentB *vec3.T, t float32) vec3.T {
	t2 := t * t

	f := 6*t2 - 6*t
	result := pointA.Scaled(f)

	f = 3*t2 - 4*t + 1
	tAf := tangentA.Scaled(f)
	result.Add(&tAf)

	f = 3*t2 - 2*t
	tBf := tangentB.Scaled(f)
	result.Add(&tBf)

	f = -6*t2 + 6*t
	pBf := pointB.Scaled(f)
	result.Add(&pBf)

	return result
}

// Length returns the arc length of a hermit spline from pointA to t (0,1)
// using 16-point Gauss-Legendre quadrature.
func Length(pointA, tangentA, pointB, tangentB *vec3.T, t float32) float32 {
	if t <= 0 {
		return 0
	}
	var nodes = [8]float32{
		0.09501251, 0.28160355, 0.45801678, 0.61787624,
		0.75540441, 0.86563120, 0.94457502, 0.98940093,
	}
	var weights = [8]float32{
		0.18945061, 0.18260342, 0.16915652, 0.14959599,
		0.12462897, 0.09515851, 0.06225352, 0.02715246,
	}
	halfT := 0.5 * t
	var sum float32
	for i := range nodes {
		d1 := Tangent(pointA, tangentA, pointB, tangentB, halfT*(1-nodes[i]))
		d2 := Tangent(pointA, tangentA, pointB, tangentB, halfT*(1+nodes[i]))
		sum += weights[i] * (d1.Length() + d2.Length())
	}
	return halfT * sum
}
