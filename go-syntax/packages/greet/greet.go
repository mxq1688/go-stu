// Package greet 是一个独立的子包，用来演示包导入和导出规则。
package greet

// Version 是示例包的版本号。
const Version = "1.0.0"

// Hello 返回对 name 的问候，name 为空时使用 world。
func Hello(name string) string {
	if name == "" {
		name = "world"
	}
	return "Hello, " + name + "!"
}
