package types_test

import (
	"fmt"

	"go-syntax/types"
)

func ExamplePoint() {
	p := types.Point{X: 1, Y: 2}
	next := p.Move(1, 1)
	p.Scale(2)
	fmt.Println(p, next)
	// Output: (2, 4) (2, 3)
}

func ExampleTotalArea() {
	shapes := []types.Shape{
		types.Circle{Radius: 1},
		types.Rect{Width: 2, Height: 3},
	}
	fmt.Printf("%.2f\n", types.TotalArea(shapes))
	// Output: 9.14
}
