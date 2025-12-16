package structures

import "math"

type Shape interface {
	Area() float64
	Perimeter() float64
	IsLargerThan(other Shape) bool
}

type Circle struct {
	Radius float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Triangle struct {
	A float64
	B float64
	C float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}	

func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}	

func (c Circle) IsLargerThan(other Shape) bool {
	return c.Area() > other.Area()
}

func (r Rectangle) IsLargerThan(other Shape) bool {
	return r.Area() > other.Area()
}

func (t Triangle) IsLargerThan(other Shape) bool {
	return t.Area() > other.Area()
}

func (r Rectangle) TransformToSquare() Rectangle {
	side := math.Max(r.Width, r.Height)
	return Rectangle{Width: side, Height: side}
}

func SortShapes(shapes []Shape) []Shape {
	sorted := make([]Shape, len(shapes))
	copy(sorted, shapes)
	for i := 0; i < len(sorted)-1; i++ {
		for j := 0; j < len(sorted)-i-1; j++ {
			if sorted[j].Area() > sorted[j+1].Area() {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}
	return sorted
}

func FilterShapes(shapes []Shape, threshold float64) []Shape {
	var filtered []Shape
	for _, s := range shapes {
		if s.Area() > threshold {
			filtered = append(filtered, s)
		}	
	}
	return filtered
}