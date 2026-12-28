package bezier2

import (
	"testing"

	math "github.com/chewxy/math32"
	"github.com/ungerik/go3d/vec2"
)

func TestPoint(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 1}, vec2.T{2, 1}, vec2.T{3, 0}}
	if got, want := b.Point(0), (vec2.T{0, 0}); got != want {
		t.Errorf("cubic bezier point at t=0 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(1), (vec2.T{3, 0}); got != want {
		t.Errorf("cubic bezier point at t=1 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.5), (vec2.T{1.5, 0.75}); got != want {
		t.Errorf("cubic bezier point at t=0.5 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.25), (vec2.T{0.75, 0.5625}); got != want {
		t.Errorf("cubic bezier point at t=0.25 failed, got %v, want %v", got, want)
	}
	if got, want := b.Point(0.75), (vec2.T{2.25, 0.5625}); got != want {
		t.Errorf("cubic bezier point at t=0.75 failed, got %v, want %v", got, want)
	}
}

func TestTangent(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 1}, vec2.T{2, 1}, vec2.T{3, 0}}
	if got, want := b.Tangent(0), (vec2.T{3, 3}); got != want {
		t.Errorf("cubic bezier tangent at t=0 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(1), (vec2.T{3, -3}); got != want {
		t.Errorf("cubic bezier tangent at t=1 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.5), (vec2.T{3, 0}); got != want {
		t.Errorf("cubic bezier tangent at t=0.5 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.25), (vec2.T{3, 1.5}); got != want {
		t.Errorf("cubic bezier tangent at t=0.25 failed, got %v, want %v", got, want)
	}
	if got, want := b.Tangent(0.75), (vec2.T{3, -1.5}); got != want {
		t.Errorf("cubic bezier tangent at t=0.75 failed, got %v, want %v", got, want)
	}
}

func TestParseAndString(t *testing.T) {
	orig := T{vec2.T{-1.5, 2.25}, vec2.T{0.5, -3.5}, vec2.T{4.0, 1.25}, vec2.T{7.5, -0.75}}
	parsed, err := Parse(orig.String())
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}
	if !parsed.P0.PracticallyEquals(&orig.P0, 1e-5) ||
		!parsed.P1.PracticallyEquals(&orig.P1, 1e-5) ||
		!parsed.P2.PracticallyEquals(&orig.P2, 1e-5) ||
		!parsed.P3.PracticallyEquals(&orig.P3, 1e-5) {
		t.Errorf("Parse(String()) = %v, want %v", parsed, orig)
	}
}

func TestTangentFiniteDifference(t *testing.T) {
	b := T{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{2, -1}, vec2.T{3, 1}}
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
	curved := T{vec2.T{0, 0}, vec2.T{1, 2}, vec2.T{2, -1}, vec2.T{3, 1}}

	// t <= 0 must return 0.
	if got := curved.Length(0); got != 0 {
		t.Errorf("Length(0) = %v, want 0", got)
	}
	if got := curved.Length(-0.5); got != 0 {
		t.Errorf("Length(-0.5) = %v, want 0", got)
	}

	// Straight line exact length and translation invariance.
	line := T{vec2.T{0, 0}, vec2.T{1, 4.0 / 3.0}, vec2.T{2, 8.0 / 3.0}, vec2.T{3, 4}}
	if got := line.Length(1); math.Abs(got-5) > 1e-4 {
		t.Errorf("straight line Length(1) = %v, want 5", got)
	}
	if got := line.Length(0.5); math.Abs(got-2.5) > 1e-4 {
		t.Errorf("straight line Length(0.5) = %v, want 2.5", got)
	}
	offset := vec2.T{100, -50}
	shifted := T{
		vec2.Add(&curved.P0, &offset),
		vec2.Add(&curved.P1, &offset),
		vec2.Add(&curved.P2, &offset),
		vec2.Add(&curved.P3, &offset),
	}
	if math.Abs(shifted.Length(1)-curved.Length(1)) > 1e-4 {
		t.Errorf("Length not translation-invariant: shifted=%v, orig=%v", shifted.Length(1), curved.Length(1))
	}

	// Monotonicity and agreement with high-resolution polyline integration.
	prev := float32(-1)
	const steps = 2000
	for _, u := range []float32{0.25, 0.5, 0.75, 1.0} {
		got := curved.Length(u)
		if got <= prev {
			t.Errorf("Length not strictly increasing at t=%v: %v <= %v", u, got, prev)
		}
		prev = got

		var poly float32
		p0 := curved.Point(0)
		for i := 1; i <= steps; i++ {
			p1 := curved.Point(u * float32(i) / steps)
			d := vec2.Sub(&p1, &p0)
			poly += d.Length()
			p0 = p1
		}
		if math.Abs(got-poly) > 1e-3 {
			t.Errorf("Length(%v) = %v, polyline = %v", u, got, poly)
		}
	}
}
