// 演示 error 值、自定义错误、defer 和 panic/recover。
package main

import (
	stderrors "errors"
	"fmt"
)

// ErrDivideByZero 表示除数为零。
var ErrDivideByZero = stderrors.New("divide by zero")

// Divide 返回 a/b，b 为 0 时返回 ErrDivideByZero。
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

// ValidationError 表示字段校验失败。
type ValidationError struct {
	Field string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid field: %s", e.Field)
}

// Validate 校验用户名不能为空。
func Validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name"}
	}
	return nil
}

// NamedResult 演示 defer 修改命名返回值。
func NamedResult() (n int) {
	defer func() {
		n++
	}()
	return 0
}

// Recover 执行 fn，并把 panic 转换成 error 返回。
func Recover(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	fn()
	return nil
}

func main() {
	fmt.Println(Divide(10, 2))

	_, err := Divide(1, 0)
	fmt.Println(stderrors.Is(err, ErrDivideByZero))

	var invalid *ValidationError
	err = Validate("")
	fmt.Println(stderrors.As(err, &invalid), invalid.Field)

	fmt.Println(NamedResult())
	fmt.Println(Recover(func() { panic("boom") }))
}
