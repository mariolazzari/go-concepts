package shape

import "fmt"

type Square struct {
	side float64
}

func NewSquare(side float64) (*Square, error) {
	if side <= 0 {
		return nil, fmt.Errorf("side must be positive")
	}
	return &Square{side: side}, nil
}

func (s Square) Area() float64 {
	return s.side * s.side
}

func (s Square) Perimeter() float64 {
	return 4 * s.side
}

func (s Square) String() string {
	return fmt.Sprintf("Square\nArea     : %.2f\nPerimeter: %.2f\n", s.Area(), s.Perimeter())
}
