package packages_test

import (
	"fmt"

	"go-syntax/packages/greet"
)

func ExampleHello() {
	fmt.Println(greet.Hello("Go"))
	fmt.Println(greet.Hello(""))
	fmt.Println(greet.Version)
	// Output:
	// Hello, Go!
	// Hello, world!
	// 1.0.0
}
