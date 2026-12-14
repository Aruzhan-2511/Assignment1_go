package shapes

import "fmt"

func Run() {
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, shape := range shapes {
		fmt.Printf("%T Area: %.2f Perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
	}
}
