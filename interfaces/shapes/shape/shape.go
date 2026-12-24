package shape

type Shape interface {
	Area() float64
	Perimeter() float64
}

func TotalArea(shapes ...Shape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Area()
	}

	return total
}

func TotalPerimeter(shapes ...Shape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Perimeter()
	}

	return total
}

func LargestShape(shapes ...Shape) Shape {
	if len(shapes) == 0 {
		return nil
	}

	largest := shapes[0]
	for _, shape := range shapes[1:] {
		if shape.Area() > largest.Area() {
			largest = shape
		}
	}

	return largest
}
