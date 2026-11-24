package basics_test

import (
	"fmt"

	"go-syntax/basics"
)

func ExampleClassify() {
	for _, score := range []int{85, 65, 30} {
		fmt.Println(score, basics.Classify(score))
	}
	// Output:
	// 85 high
	// 65 mid
	// 30 low
}

func ExampleSumTo() {
	fmt.Println(basics.SumTo(10))
	// Output: 55
}

func ExampleFizzBuzz() {
	fmt.Println(basics.FizzBuzz(15))
	// Output: [1 2 Fizz 4 Buzz Fizz 7 8 Fizz Buzz 11 Fizz 13 14 FizzBuzz]
}
