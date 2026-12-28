package qbezier2

import (
	"math"
	"testing"

	"github.com/ungerik/go3d/float64/vec2"
)

func TestPoint(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 1}, vec2.T{2, 0}}
	if got, want := b.Point(0), (vec2.T{0, 0}); got != want {
		t.Errorf("quadratic bezier point at t=0 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(1), (vec2.T{2, 0}); got != want {
		t.Errorf("quadratic bezier point at t=1 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.5), (vec2.T{1.0, 0.5}); got != want {
		t.Errorf("quadratic bezier point at t=0.5 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.25), (vec2.T{0.5, 0.375}); got != want {
		t.Errorf("quadratic bezier point at t=0.25 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.75), (vec2.T{1.5, 0.375}); got != want {
		t.Errorf("quadratic bezier point at t=0.75 failed, got %v, want %v", got, want)
	}
}

func TestTangent(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 1}, vec2.T{2, 0}}
	if got, want := b.Tangent(0), (vec2.T{2, 2}); got != want {
		t.Errorf("quadratic bezier tangent at t=0 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(1), (vec2.T{2, -2}); got != want {
		t.Errorf("quadratic bezier tangent at t=1 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.5), (vec2.T{2, 0}); got != want {
		t.Errorf("quadratic bezier tangent at t=0.5 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.25), (vec2.T{2, 1}); got != want {
		t.Errorf("quadratic bezier tangent at t=0.25 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.75), (vec2.T{2, -1}); got != want {
		t.Errorf("quadratic bezier tangent at t=0.75 failed, got %v, want %v", got, want)
	}
}

func TestParseAndString(t *testing.T) {
	orig := T{vec2.T{-1.5, 2.25}, vec2.T{0.5, -3.5}, vec2.T{4.0, 1.25}}
	parsed, err := Parse(orig.String())
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}
	if !parsed.P0.PracticallyEquals(&orig.P0, 1e-12) ||
		!parsed.P1.PracticallyEquals(&orig.P1, 1e-12) ||
		!parsed.P2.PracticallyEquals(&orig.P2, 1e-12) {
		t.Errorf("Parse(String()) = %v, want %v", parsed, orig)
	}
}

func TestTangentFiniteDifference(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{3, -1}}
	const h = 1e-6
	for _, u := range []float64{0.1, 0.25, 0.5, 0.75, 0.9} {
		got := b.Tangent(u)
		pPlus := b.Point(u + h)
		pMinus := b.Point(u - h)
		fd := vec2.Sub(&pPlus, &pMinus)
		fd.Scale(1 / (2 * h))
		if !got.PracticallyEquals(&fd, 1e-5) {
			t.Errorf("Tangent(%v) = %v, finite-diff = %v", u, got, fd)
		}
	}
}

func TestLength(t *testing.T) {
	// t <= 0 must return 0.
	b := T{vec2.T{0, 0}, vec2.T{1, 1}, vec2.T{2, 0}}
	if got := b.Length(0); got != 0 {
		t.Errorf("Length(0) = %v, want 0", got)
	}
	if got := b.Length(-0.5); got != 0 {
		t.Errorf("Length(-0.5) = %v, want 0", got)
	}

	// Straight line (a == 0) must return exact length without NaN.
	line := T{vec2.T{0, 0}, vec2.T{1.5, 2}, vec2.T{3, 4}}
	if got := line.Length(1); math.IsNaN(got) || math.Abs(got-5) > 1e-12 {
		t.Errorf("straight line Length(1) = %v, want 5", got)
	}
	if got := line.Length(0.5); math.IsNaN(got) || math.Abs(got-2.5) > 1e-12 {
		t.Errorf("straight line Length(0.5) = %v, want 2.5", got)
	}

	// Collinear fold-back: B(t) = (2t(1-t), 0) goes from 0 to 0.5 at t=0.5 and back to 0 at t=1.
	fold := T{vec2.T{0, 0}, vec2.T{1, 0}, vec2.T{0, 0}}
	if got := fold.Length(0.5); math.IsNaN(got) || math.Abs(got-0.5) > 1e-12 {
		t.Errorf("fold-back Length(0.5) = %v, want 0.5", got)
	}
	if got := fold.Length(1); math.IsNaN(got) || math.Abs(got-1.0) > 1e-12 {
		t.Errorf("fold-back Length(1) = %v, want 1.0", got)
	}

	// Asymmetric nearly-flat curve must agree with high-resolution numerical integration.
	asym := T{vec2.T{0, 0}, vec2.T{0, 0.01}, vec2.T{1, 0}}
	const steps = 2000
	for _, u := range []float64{0.25, 0.5, 0.75, 1.0} {
		got := asym.Length(u)
		if math.IsNaN(got) {
			t.Fatalf("asymmetric Length(%v) returned NaN", u)
		}
		var poly float64
		p0 := asym.Point(0)
		for i := 1; i <= steps; i++ {
			p1 := asym.Point(u * float64(i) / steps)
			d := vec2.Sub(&p1, &p0)
			poly += d.Length()
			p0 = p1
		}
		if math.Abs(got-poly) > 1e-5 {
			t.Errorf("asymmetric Length(%v) = %v, polyline = %v", u, got, poly)
		}
	}
}

// TestLengthMatchesQuadrature compares Length with a fine numerical
// integration of the speed. The curves include almost straight ones
// with an almost centered P1, whose speed is almost constant.
func TestLengthMatchesQuadrature(t *testing.T) {
	curves := []T{
		{vec2.T{0, 0}, vec2.T{0.5, 0.1}, vec2.T{0.8, 0.5}},
		{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{3, 0}},
		{vec2.T{0, 0}, vec2.T{0, 0}, vec2.T{1, 1}},
		{vec2.T{0, 0}, vec2.T{1, 1e-3}, vec2.T{0.1, 0}},
		{vec2.T{1000, 1000}, vec2.T{1001, 1001.5}, vec2.T{1002, 1001}},
	}
	for h := float64(1); h > 1e-20; h /= 10 {
		curves = append(curves,
			T{vec2.T{0, 0}, vec2.T{0.5, h}, vec2.T{1, 0}},
			T{vec2.T{0, 0}, vec2.T{0.5 + h, 0}, vec2.T{1, 0}},
			T{vec2.T{0, 0}, vec2.T{0.5 - h, h}, vec2.T{1, 0}},
		)
	}
	for _, curve := range curves {
		for _, end := range []float64{1e-3, 0.1, 0.5, 1, 2} {
			want := integratedLength(&curve, end)
			if got := curve.Length(end); !(math.Abs(got-want) <= 1e-9*want) {
				t.Errorf("%v: Length(%v) = %v, want %v", curve, end, got, want)
			}
		}
	}
}

// integratedLength integrates the speed of the curve
// from 0 to end with the midpoint rule.
func integratedLength(curve *T, end float64) float64 {
	const steps = 20_000
	var d0, d1 [2]float64
	for i := range d0 {
		p0, p1, p2 := curve.P0[i], curve.P1[i], curve.P2[i]
		d0[i] = 2 * (p1 - p0)
		d1[i] = 2 * (p2 - p1)
	}
	var sum float64
	for i := range steps {
		u := end * (float64(i) + 0.5) / steps
		sum += math.Hypot(d0[0]+(d1[0]-d0[0])*u, d0[1]+(d1[1]-d0[1])*u)
	}
	return sum * end / steps
}

func TestLengthExtremeScales(t *testing.T) {
	const tiny = math.SmallestNonzeroFloat64
	for _, test := range []struct {
		name      string
		curve     T
		end, want float64
	}{
		{"tiny curve starting with zero speed", T{vec2.T{0, 0}, vec2.T{0, 0}, vec2.T{1e-150, 0}}, 1e-13, 1e-176},
		{"smallest parameter", T{vec2.T{0, 0}, vec2.T{1e150, 0}, vec2.T{2e150, 0}}, tiny, tiny * 2e150},
		{"close points far from the origin", T{vec2.T{0.9999999999999777, 0}, vec2.T{1, 0}, vec2.T{1.0000000000000224, 0}}, 1, 4.474198789239381e-14},
		{"single point", T{vec2.T{3, 4}, vec2.T{3, 4}, vec2.T{3, 4}}, 1, 0},
	} {
		if got := test.curve.Length(test.end); !(math.Abs(got-test.want) <= 1e-12*test.want) {
			t.Errorf("%s: Length(%v) = %v, want %v", test.name, test.end, got, test.want)
		}
	}

	curve := T{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{3, 0}}
	want := curve.Length(1)
	for _, scale := range []float64{1e-300, 1e-160, 1e160, 1e300} {
		scaled := T{curve.P0.Scaled(scale), curve.P1.Scaled(scale), curve.P2.Scaled(scale)}
		if got := scaled.Length(1) / scale; !(math.Abs(got-want) <= 1e-12*want) {
			t.Errorf("curve scaled by %v: Length(1) = %v, want %v", scale, got, want)
		}
	}
}
