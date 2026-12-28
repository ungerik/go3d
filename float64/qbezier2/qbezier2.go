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
	// For v from 0 to 1, the derivative of the spline is B'(t*v) = 2*(d*v + e).
	// This order of subtractions is exact for points close to each other.
	e := vec2.Sub(p1, p0)
	d := vec2.Sub(p2, p1)
	d.Sub(&e).Scale(t)

	// Divide by the largest component to keep the squares in range
	scale := max(math.Abs(d[0]), math.Abs(d[1]), math.Abs(e[0]), math.Abs(e[1]))
	if scale == 0 {
		return 0
	}
	d = vec2.T{d[0] / scale, d[1] / scale}
	e = vec2.T{e[0] / scale, e[1] / scale}

	// ||d*v + e||^2 = a*v*v + 2*b*v + c
	a := d.LengthSqr()
	b := vec2.Dot(&d, &e)
	c := e.LengthSqr()

	var integral float64 // of ||d*v + e|| for v from 0 to 1
	if a <= 0.01*c {
		// The speed is constant or changes only slightly.
		// The closed form below would subtract almost equal numbers,
		// but the speed is so smooth that 5-point Gauss-Legendre
		// quadrature is exact up to rounding.
		const (
			node1, weight1 = 0.5384693101056831, 0.4786286704993665
			node2, weight2 = 0.9061798459386640, 0.2369268850561891
			weight0        = 0.5688888888888889
		)
		speed := func(node float64) float64 {
			v := 0.5 * (1 + node)
			return math.Sqrt((a*v+2*b)*v + c)
		}
		integral = 0.5 * (weight0*speed(0) +
			weight1*(speed(-node1)+speed(node1)) +
			weight2*(speed(-node2)+speed(node2)))
	} else {
		// With the parameter v0 of the slowest point,
		// ||d*v + e|| = sqrt(a) * sqrt((v-v0)^2 + k*k).
		// k is 0 if the control points are collinear.
		// The cross product gives k without the cancellation of a*c - b*b.
		v0 := -b / a
		k := math.Abs(vec2.Cross(&d, &e)) / a
		antiderivative := func(x float64) float64 {
			sum := x * math.Sqrt(x*x+k*k)
			if k*k > 0 {
				sum += k * k * math.Asinh(x/k)
			}
			return 0.5 * sum
		}
		integral = math.Sqrt(a) * (antiderivative(1-v0) - antiderivative(-v0))
	}
	return t * (2 * scale * integral)
}
