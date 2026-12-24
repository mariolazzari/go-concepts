package main

import (
	"fmt"
	"log"

	"github.com/mariolazzari/go-concepts/interfaces/shapes/shape"
)

func main() {
	sq1, err := shape.NewSquare(2)
	if err != nil {
		log.Fatal(err)
	}
	sq2, err := shape.NewSquare(5)
	if err != nil {
		log.Fatal(err)
	}
	tr1, err := shape.NewTriangle(2, 3)
	if err != nil {
		log.Fatal(err)
	}
	c1, err := shape.NewCircle(10)
	if err != nil {
		log.Fatal(err)
	}

	shapes := []shape.Shape{sq1, sq2, tr1, c1}

	for _, s := range shapes {
		fmt.Println(s)
	}

	fmt.Printf("Total Area     : %.2f\n", shape.TotalArea(shapes...))
	fmt.Printf("Total Perimeter: %.2f\n", shape.TotalPerimeter(shapes...))
	largest := shape.LargestShape(shapes...)
	if largest != nil {
		fmt.Printf("Lagest Shape: %v\n", largest)
	}

	err = c1.Scale(0.1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Circle after scaling", c1)

	largest = shape.LargestShape(shapes...)
	if largest != nil {
		fmt.Printf("Lagest Shape: %v\n", largest)
	}
}
