package vec3

import (
	"math"
	"testing"
)

func TestBoxContainsPoint(t *testing.T) {
	b := Box{Min: T{-1, 0, 2}, Max: T{3, 4, 6}}

	tests := []struct {
		name string
		p    T
		want bool
	}{
		{"inside", T{1, 2, 4}, true},
		{"min corner", T{-1, 0, 2}, true},
		{"max corner", T{3, 4, 6}, true},
		{"outside -X", T{-1.1, 2, 4}, false},
		{"outside +X", T{3.1, 2, 4}, false},
		{"outside -Y", T{1, -0.1, 4}, false},
		{"outside +Y", T{1, 4.1, 4}, false},
		{"outside -Z", T{1, 2, 1.9}, false},
		{"outside +Z", T{1, 2, 6.1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := b.ContainsPoint(&tt.p); got != tt.want {
				t.Errorf("ContainsPoint(%v) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}
}

func TestBoxCenter(t *testing.T) {
	b := Box{Min: T{-2, 0, 4}, Max: T{6, 10, 8}}
	if got, want := b.Center(), (T{2, 5, 6}); got != want {
		t.Errorf("Center() = %v, want %v", got, want)
	}

	// Large finite coordinates whose sum Min+Max would overflow float64.
	large := Box{Min: T{1e308, 1e308, 1e308}, Max: T{1.5e308, 1.5e308, 1.5e308}}
	c := large.Center()
	for i, v := range c {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			t.Fatalf("large Box.Center()[%d] = %v, want finite", i, v)
		}
		if !PracticallyEquals(v, 1.25e308, 1e296) {
			t.Errorf("large Box.Center()[%d] = %v, want 1.25e308", i, v)
		}
	}
}

func TestBoxDiagonal(t *testing.T) {
	b := Box{Min: T{-1, 2, 3}, Max: T{4, 7, 10}}
	if got, want := b.Diagonal(), (T{5, 5, 7}); got != want {
		t.Errorf("Diagonal() = %v, want %v", got, want)
	}

	point := Box{Min: T{2, 2, 2}, Max: T{2, 2, 2}}
	if got := point.Diagonal(); got != Zero {
		t.Errorf("point Box.Diagonal() = %v, want Zero", got)
	}
}

func TestBoxIntersects(t *testing.T) {
	base := Box{Min: T{0, 0, 0}, Max: T{2, 2, 2}}

	tests := []struct {
		name  string
		other Box
		want  bool
	}{
		{"overlapping", Box{T{1, 1, 1}, T{3, 3, 3}}, true},
		{"contained", Box{T{0.5, 0.5, 0.5}, T{1.5, 1.5, 1.5}}, true},
		{"touching corner", Box{T{2, 2, 2}, T{4, 4, 4}}, true},
		{"touching face", Box{T{2, 0, 0}, T{4, 2, 2}}, true},
		{"disjoint X", Box{T{3, 0, 0}, T{4, 2, 2}}, false},
		{"disjoint Y", Box{T{0, -3, 0}, T{2, -1, 2}}, false},
		{"disjoint Z", Box{T{0, 0, 2.1}, T{2, 2, 4}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := base.Intersects(&tt.other); got != tt.want {
				t.Errorf("base.Intersects(%v) = %v, want %v", tt.other, got, tt.want)
			}
			if got := tt.other.Intersects(&base); got != tt.want {
				t.Errorf("other.Intersects(base) = %v, want %v", got, tt.want)
			}
		})
	}

	// Large finite boxes must intersect themselves without overflow.
	large := Box{Min: T{1e308, 1e308, 1e308}, Max: T{1.5e308, 1.5e308, 1.5e308}}
	if !large.Intersects(&large) {
		t.Errorf("large Box.Intersects(&large) = false, want true")
	}
	if !MaxBox.Intersects(&MaxBox) {
		t.Errorf("MaxBox.Intersects(&MaxBox) = false, want true")
	}
}

func TestBoxJoinAndJoined(t *testing.T) {
	a := Box{Min: T{0, 1, 2}, Max: T{3, 4, 5}}
	b := Box{Min: T{-2, 3, 0}, Max: T{1, 8, 6}}
	want := Box{Min: T{-2, 1, 0}, Max: T{3, 8, 6}}

	joined := Joined(&a, &b)
	if joined != want {
		t.Errorf("Joined() = %v, want %v", joined, want)
	}
	if a != (Box{Min: T{0, 1, 2}, Max: T{3, 4, 5}}) || b != (Box{Min: T{-2, 3, 0}, Max: T{1, 8, 6}}) {
		t.Errorf("Joined() mutated input boxes")
	}

	a.Join(&b)
	if a != want {
		t.Errorf("Join() = %v, want %v", a, want)
	}
}

func TestBoxParseString(t *testing.T) {
	orig := Box{Min: T{-1.5, 2, 3.25}, Max: T{4, 5.5, 6}}
	s := orig.String()
	parsed, err := ParseBox(s)
	if err != nil {
		t.Fatalf("ParseBox(%q) returned unexpected error: %v", s, err)
	}
	if parsed != orig {
		t.Errorf("ParseBox(%q) = %v, want %v", s, parsed, orig)
	}

	if _, err := ParseBox("1 2 3"); err == nil {
		t.Errorf("ParseBox with incomplete input expected error, got nil")
	}
}
