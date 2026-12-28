// Package qbezier2 contains functions for 2D quadratic Bezier splines.
// See: http://en.wikipedia.org/wiki/B%C3%A9zier_curve
package qbezier2

import (
	"fmt"
	"math"

	"github.com/ungerik/go3d/float64/vec2"
)

// T holds the data to define a quadratic bezier spline.
type T struct {
	P0, P1, P2 vec2.T
}

// Parse parses T from a string. See also String()
func Parse(s string) (r T, err error) {
	_, err = fmt.Sscan(s,
		&r.P0[0], &r.P0[1],
		&r.P1[0], &r.P1[1],
		&r.P2[0], &r.P2[1],
	)
	return r, err
}

// String formats T as string. See also Parse().
func (bez *T) String() string {
	return fmt.Sprintf("%s %s %s",
		bez.P0.String(), bez.P1.String(), bez.P2.String(),
	)
}

// Point returns a point on a quadratic bezier spline at t (0,1).
func (bez *T) Point(t float64) vec2.T {
	return Point(&bez.P0, &bez.P1, &bez.P2, t)
}

// Tangent returns a tangent on a quadratic bezier spline at t (0,1).
func (bez *T) Tangent(t float64) vec2.T {
	return Tangent(&bez.P0, &bez.P1, &bez.P2, t)
}

// Length returns the length of a quadratic bezier spline from P0 to t (0,1).
func (bez *T) Length(t float64) float64 {
	return Length(&bez.P0, &bez.P1, &bez.P2, t)
}

// Point returns a point on a quadratic bezier spline at t (0,1).
func Point(p0, p1, p2 *vec2.T, t float64) vec2.T {
	t1 := 1.0 - t

	f := t1 * t1
	result := p0.Scaled(f)

	f = 2.0 * t1 * t
	p1f := p1.Scaled(f)
	result.Add(&p1f)

	f = t * t
	p2f := p2.Scaled(f)
	result.Add(&p2f)

	return result
}

// Tangent returns a tangent on a quadratic bezier spline at t (0,1).
func Tangent(p0, p1, p2 *vec2.T, t float64) vec2.T {
	t1 := 1.0 - t

	f := 2.0 * t1
	p1f := vec2.Sub(p1, p0)
	result := p1f.Scaled(f)

	f = 2.0 * t
	p2f := vec2.Sub(p2, p1)
	p2f.Scale(f)
	result.Add(&p2f)

	if result[0] == 0 && result[1] == 0 {
		fmt.Printf("zero tangent!  p0=%v, p1=%v, p2=%v, t=%v\n", p0, p1, p2, t)
		panic("zero tangent of qbezier2")
	}

	return result
}

// Length returns the arc length of a quadratic bezier spline from p0 to t (0,1).
func Length(p0, p1, p2 *vec2.T, t float64) float64 {
	if t <= 0 {
		return 0
	}
	// The derivative of the spline is B'(u) = 2*u*d + e
	d := vec2.T{p0[0] - 2*p1[0] + p2[0], p0[1] - 2*p1[1] + p2[1]}
	e := vec2.T{2 * (p1[0] - p0[0]), 2 * (p1[1] - p0[1])}

	// The squared speed is ||B'(u)||^2 = a*u*u + b*u + c
	a := 4 * d.LengthSqr()
	b := 4 * vec2.Dot(&d, &e)
	c := e.LengthSqr()

	if a*t*t <= 0.01*c {
		// The speed is constant or changes only slightly.
		// The closed form below would subtract almost equal numbers,
		// but the speed is so smooth that 5-point Gauss-Legendre
		// quadrature is exact up to rounding.
		const (
			node1, weight1 = 0.5384693101056831, 0.4786286704993665
			node2, weight2 = 0.9061798459386640, 0.2369268850561891
			weight0        = 0.5688888888888889
		)
		halfT := 0.5 * t
		speed := func(node float64) float64 {
			u := halfT * (1 + node)
			return math.Sqrt((a*u+b)*u + c)
		}
		return halfT * (weight0*speed(0) +
			weight1*(speed(-node1)+speed(node1)) +
			weight2*(speed(-node2)+speed(node2)))
	}

	// With the parameter u0 of the slowest point,
	// the speed is sqrt(a) * sqrt((u-u0)^2 + k*k).
	// k is 0 if the control points are collinear.
	// The cross product gives k without the cancellation of 4*a*c - b*b.
	u0 := -b / (2 * a)
	k := 2 * math.Abs(vec2.Cross(&d, &e)) / a
	integral := func(x float64) float64 {
		sum := x * math.Sqrt(x*x+k*k)
		if k*k > 0 {
			sum += k * k * math.Asinh(x/k)
		}
		return 0.5 * sum
	}
	return math.Sqrt(a) * (integral(t-u0) - integral(-u0))
}
