package shapes

import "fmt"
func RunMenu() {
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, s := range shapes {
		fmt.Printf("Type: %T\n", s)
		fmt.Printf("Area: %.2f\n",s.Area())
		fmt.Printf("Perimeter: %.2f\n\n", s.Perimeter())
	}
}