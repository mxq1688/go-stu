package errors_test

import (
	stderrors "errors"
	"fmt"

	errs "go-syntax/errors"
)

func ExampleDivide() {
	fmt.Println(errs.Divide(10, 2))

	_, err := errs.Divide(1, 0)
	fmt.Println(stderrors.Is(err, errs.ErrDivideByZero))
	// Output:
	// 5 <nil>
	// true
}

func ExampleValidate() {
	var invalid *errs.ValidationError
	err := errs.Validate("")
	fmt.Println(stderrors.As(err, &invalid), invalid.Field)
	// Output: true name
}

func ExampleNamedResult() {
	fmt.Println(errs.NamedResult())
	// Output: 1
}

func ExampleRecover() {
	fmt.Println(errs.Recover(func() { panic("boom") }))
	// Output: recovered: boom
}
