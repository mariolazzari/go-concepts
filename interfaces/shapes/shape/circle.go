package shape

import (
	"fmt"
	"math"
)

type Circle struct {
	radius float64
}

func NewCircle(radius float64) (*Circle, error) {
	if radius <= 0 {
		return nil, fmt.Errorf("radius must be positive")
	}

	return &Circle{radius: radius}, nil
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}

func (c Circle) String() string {
	return fmt.Sprintf("Circle\nArea     : %.2f\nPerimeter: %.2f\n", c.Area(), c.Perimeter())
}

func (c *Circle) Scale(factor float64) error {
	if factor <= 0 {
		return fmt.Errorf("factor must be positive")
	}
	c.radius *= factor
	return nil
}
