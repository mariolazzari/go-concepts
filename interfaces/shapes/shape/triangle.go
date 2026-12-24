package shape

import "fmt"

type Triangle struct {
	base   float64
	height float64
}

func NewTriangle(base, height float64) (*Triangle, error) {
	if base <= 0 {
		return nil, fmt.Errorf("base must be positive")
	}
	if height <= 0 {
		return nil, fmt.Errorf("height must be positive")
	}

	return &Triangle{base: base, height: height}, nil
}

func (t Triangle) Area() float64 {
	return t.base * t.height / 2
}

func (t Triangle) Perimeter() float64 {
	return 3 * t.base
}

func (t Triangle) String() string {
	return fmt.Sprintf("Triangle\nArea     : %.2f\nPerimeter: %.2f\n", t.Area(), t.Perimeter())
}
