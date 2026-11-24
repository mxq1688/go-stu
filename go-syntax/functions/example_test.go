package functions_test

import (
	"fmt"

	"go-syntax/functions"
)

func ExampleSwap() {
	fmt.Println(functions.Swap("left", "right"))
	// Output: right left
}

func ExampleCounter() {
	next := functions.Counter()
	fmt.Println(next(), next(), next())
	// Output: 1 2 3
}

func ExampleMap() {
	double := func(n int) int { return n * 2 }
	fmt.Println(functions.Map([]int{1, 2, 3}, double))
	// Output: [2 4 6]
}

func ExampleSum() {
	fmt.Println(functions.Sum(1, 2, 3, 4))
	// Output: 10
}

func ExampleFibonacci() {
	fmt.Println(functions.Fibonacci(10))
	// Output: 55
}
