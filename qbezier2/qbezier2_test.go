package qbezier2

import (
	"testing"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/vec2"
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
	if !parsed.P0.PracticallyEquals(&orig.P0, 1e-5) ||
		!parsed.P1.PracticallyEquals(&orig.P1, 1e-5) ||
		!parsed.P2.PracticallyEquals(&orig.P2, 1e-5) {
		t.Errorf("Parse(String()) = %v, want %v", parsed, orig)
	}
}

func TestTangentFiniteDifference(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{3, -1}}
	const h = float32(1e-3)
	for _, u := range []float32{0.1, 0.25, 0.5, 0.75, 0.9} {
		got := b.Tangent(u)
		pPlus := b.Point(u + h)
		pMinus := b.Point(u - h)
		fd := vec2.Sub(&pPlus, &pMinus)
		fd.Scale(1 / (2 * h))
		if !got.PracticallyEquals(&fd, 1e-2) {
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
	if got := line.Length(1); math.IsNaN(got) || math.Abs(got-5) > 1e-4 {
		t.Errorf("straight line Length(1) = %v, want 5", got)
	}
	if got := line.Length(0.5); math.IsNaN(got) || math.Abs(got-2.5) > 1e-4 {
		t.Errorf("straight line Length(0.5) = %v, want 2.5", got)
	}

	// Collinear fold-back: B(t) = (2t(1-t), 0) goes from 0 to 0.5 at t=0.5 and back to 0 at t=1.
	fold := T{vec2.T{0, 0}, vec2.T{1, 0}, vec2.T{0, 0}}
	if got := fold.Length(0.5); math.IsNaN(got) || math.Abs(got-0.5) > 1e-4 {
		t.Errorf("fold-back Length(0.5) = %v, want 0.5", got)
	}
	if got := fold.Length(1); math.IsNaN(got) || math.Abs(got-1.0) > 1e-4 {
		t.Errorf("fold-back Length(1) = %v, want 1.0", got)
	}

	// Asymmetric nearly-flat curve must agree with high-resolution numerical integration.
	asym := T{vec2.T{0, 0}, vec2.T{0, 0.01}, vec2.T{1, 0}}
	const steps = 2000
	for _, u := range []float32{0.25, 0.5, 0.75, 1.0} {
		got := asym.Length(u)
		if math.IsNaN(got) {
			t.Fatalf("asymmetric Length(%v) returned NaN", u)
		}
		var poly float32
		p0 := asym.Point(0)
		for i := 1; i <= steps; i++ {
			p1 := asym.Point(u * float32(i) / steps)
			d := vec2.Sub(&p1, &p0)
			poly += d.Length()
			p0 = p1
		}
		if math.Abs(got-poly) > 1e-3 {
			t.Errorf("asymmetric Length(%v) = %v, polyline = %v", u, got, poly)
		}
	}
}
