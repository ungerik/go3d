package vec2

import "testing"

func TestRectIntersects(t *testing.T) {
	rect := Rect{Min: T{0, 10}, Max: T{5, 20}}

	tests := []struct {
		name  string
		other Rect
		want  bool
	}{
		{"same", rect, true},
		{"overlap", Rect{Min: T{4, 15}, Max: T{8, 30}}, true},
		{"touching corner", Rect{Min: T{5, 20}, Max: T{6, 21}}, true},
		{"left", Rect{Min: T{-3, 10}, Max: T{-1, 20}}, false},
		{"right", Rect{Min: T{6, 10}, Max: T{8, 20}}, false},
		{"below", Rect{Min: T{0, 1}, Max: T{5, 2}}, false},
		{"above", Rect{Min: T{0, 21}, Max: T{5, 30}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rect.Intersects(&tt.other); got != tt.want {
				t.Errorf("Intersects() = %v, want %v", got, tt.want)
			}
			if got := tt.other.Intersects(&rect); got != tt.want {
				t.Errorf("reversed Intersects() = %v, want %v", got, tt.want)
			}
		})
	}
}
