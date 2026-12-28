// Package bezier2 contains a float32 type T and functions for 2D cubic Bezier splines.
// See: http://en.wikipedia.org/wiki/B%C3%A9zier_curve
package bezier2

import (
	"fmt"

	"github.com/ungerik/go3d/vec2"
)

// T holds the data to define a cubic bezier spline.
type T struct {
	P0, P1, P2, P3 vec2.T
}

// Parse parses T from a string. See also String()
func Parse(s string) (r T, err error) {
	_, err = fmt.Sscan(s,
		&r.P0[0], &r.P0[1],
		&r.P1[0], &r.P1[1],
		&r.P2[0], &r.P2[1],
		&r.P3[0], &r.P3[1],
	)
	return r, err
}

// String formats T as string. See also Parse().
func (bez *T) String() string {
	return fmt.Sprintf("%s %s %s %s",
		bez.P0.String(), bez.P1.String(),
		bez.P2.String(), bez.P3.String(),
	)
}

// Point returns a point on a cubic bezier spline at t (0,1).
func (bez *T) Point(t float32) vec2.T {
	return Point(&bez.P0, &bez.P1, &bez.P2, &bez.P3, t)
}

// Tangent returns a tangent on a cubic bezier spline at t (0,1).
func (bez *T) Tangent(t float32) vec2.T {
	return Tangent(&bez.P0, &bez.P1, &bez.P2, &bez.P3, t)
}

// Length returns the length of a cubic bezier spline from P0 to t (0,1).
func (bez *T) Length(t float32) float32 {
	return Length(&bez.P0, &bez.P1, &bez.P2, &bez.P3, t)
}

// Point returns a point on a cubic bezier spline at t (0,1).
func Point(p0, p1, p2, p3 *vec2.T, t float32) vec2.T {
	t1 := 1.0 - t

	f := t1 * t1 * t1
	result := p0.Scaled(f)

	f = 3.0 * t1 * t1 * t
	p1f := p1.Scaled(f)
	result.Add(&p1f)

	f = 3.0 * t1 * t * t
	p2f := p2.Scaled(f)
	result.Add(&p2f)

	f = t * t * t
	p3f := p3.Scaled(f)
	result.Add(&p3f)

	return result
}

// Tangent returns a tangent on a cubic bezier spline at t (0,1).
func Tangent(p0, p1, p2, p3 *vec2.T, t float32) vec2.T {
	t1 := 1.0 - t

	f := 3.0 * t1 * t1
	p1f := vec2.Sub(p1, p0)
	result := p1f.Scaled(f)

	f = 6.0 * t1 * t
	p2f := vec2.Sub(p2, p1)
	p2f.Scale(f)
	result.Add(&p2f)

	f = 3.0 * t * t
	p3f := vec2.Sub(p3, p2)
	p3f.Scale(f)
	result.Add(&p3f)

	if result[0] == 0 && result[1] == 0 {
		fmt.Printf("zero tangent!  p0=%v, p1=%v, p2=%v, p3=%v, t=%v\n", p0, p1, p2, p3, t)
		panic("zero tangent of bezier2")
	}

	return result
}

// Length returns the arc length of a cubic bezier spline from p0 to t (0,1)
// using 16-point Gauss-Legendre quadrature.
func Length(p0, p1, p2, p3 *vec2.T, t float32) float32 {
	if t <= 0 {
		return 0
	}
	// Symmetric positive nodes and weights for 16-point Gauss-Legendre quadrature on [-1, 1].
	var nodes = [8]float32{
		0.09501251, 0.28160355, 0.45801678, 0.61787624,
		0.75540441, 0.86563120, 0.94457502, 0.98940093,
	}
	var weights = [8]float32{
		0.18945061, 0.18260342, 0.16915652, 0.14959599,
		0.12462897, 0.09515851, 0.06225352, 0.02715246,
	}
	d0 := vec2.Sub(p1, p0)
	d1 := vec2.Sub(p2, p1)
	d2 := vec2.Sub(p3, p2)
	speed := func(u float32) float32 {
		u1 := 1 - u
		a := 3 * u1 * u1
		b := 6 * u1 * u
		c := 3 * u * u
		v := vec2.T{
			a*d0[0] + b*d1[0] + c*d2[0],
			a*d0[1] + b*d1[1] + c*d2[1],
		}
		return v.Length()
	}
	halfT := 0.5 * t
	var sum float32
	for i := range nodes {
		sum += weights[i] * (speed(halfT*(1-nodes[i])) + speed(halfT*(1+nodes[i])))
	}
	return halfT * sum
}
