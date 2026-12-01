// 演示包的导入和导出规则：只有首字母大写的标识符才能被外部包使用。
package main

import (
	"fmt"

	"go-syntax/packages/greet"
)

func main() {
	fmt.Println(greet.Hello("Go"))
	fmt.Println(greet.Hello(""))
	fmt.Println(greet.Version)
}
