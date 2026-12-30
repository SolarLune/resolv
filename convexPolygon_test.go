package resolv

import "testing"

func TestCollinearLineIntersection(t *testing.T) {
	line := newCollidingLine(0, 0, 10, 0)
	for _, tt := range []struct {
		name  string
		a, b  collidingLine
		point Vector
		hit   bool
	}{
		{"partial", line, newCollidingLine(5, 0, 15, 0), Vector{5, 0}, true},
		{"reversed", line, newCollidingLine(8, 0, 3, 0), Vector{3, 0}, true},
		{"identical", line, line, Vector{0, 0}, true},
		{"vertical", newCollidingLine(2, 8, 2, 0), newCollidingLine(2, 4, 2, 1), Vector{2, 4}, true},
		{"diagonal", newCollidingLine(1, 1, 4, 4), newCollidingLine(0, 0, 2, 2), Vector{1, 1}, true},
		{"endpoint only", line, newCollidingLine(10, 0, 12, 0), Vector{}, false},
		{"separate", line, newCollidingLine(12, 0, 15, 0), Vector{}, false},
		{"parallel", line, newCollidingLine(0, 1, 10, 1), Vector{}, false},
		{"zero length", line, newCollidingLine(4, 0, 4, 0), Vector{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			point, ok := tt.a.IntersectionPointsLine(tt.b)
			if ok != tt.hit || !point.Equals(tt.point) {
				t.Errorf("got (%v, %v), want (%v, %v)", point, ok, tt.point, tt.hit)
			}
		})
	}
}

func TestCoincidentRectangles(t *testing.T) {
	a := NewRectangle(0, 0, 10, 10)
	b := NewRectangle(0, 0, 10, 10)
	if a.Intersection(b).IsEmpty() {
		t.Error("identical rectangles should intersect")
	}
}

func TestInsideRayAlongHorizontalEdge(t *testing.T) {
	rect := NewRectangle(0, 0, 10, 10)
	if (Vector{-10, -5}).IsInside(rect) {
		t.Error("point beyond the rectangle on its top edge extension should be outside")
	}
}

func TestOverlappingLines(t *testing.T) {
	a := NewLine(0, 0, 10, 0)
	b := NewLine(5, 0, 15, 0)
	if a.Intersection(b).IsEmpty() {
		t.Error("overlapping horizontal lines should intersect")
	}
}
