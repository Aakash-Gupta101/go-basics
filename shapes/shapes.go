package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r *Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

type Circle struct {
	Radius float64
}

func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c *Circle) Scale(factor float64) {
	c.Radius *= factor
}

type Named struct {
	Shape
	Name string
}

func (n Named) String() string {
	return fmt.Sprintf("%s (area %.2f, perimeter %.2f)", n.Name, n.Area(), n.Perimeter())
}

func Largest(list ...Shape) Shape {
	var biggest Shape
	for _, s := range list {
		switch v := s.(type) {
		case nil:
			continue
		case Named:
			if v.Shape == nil {
				continue
			}
		}
		if biggest == nil || s.Area() > biggest.Area() {
			biggest = s
		}
	}
	return biggest
}
