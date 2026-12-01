// 演示函数、多返回值、闭包、回调和可变参数。
package main

import "fmt"

// Add 返回两数之和。
func Add(a, b int) int {
	return a + b
}

// Swap 返回交换顺序后的两个字符串。
func Swap(a, b string) (string, string) {
	return b, a
}

// Counter 返回一个闭包，每次调用返回递增的计数。
func Counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// Map 对 nums 中的每个元素应用 f，返回新切片。
func Map(nums []int, f func(int) int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		out[i] = f(n)
	}
	return out
}

// Sum 返回所有参数之和。
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Fibonacci 返回第 n 个斐波那契数，n 从 0 开始。
func Fibonacci(n int) int {
	if n < 2 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

func main() {
	fmt.Println(Swap("left", "right"))

	next := Counter()
	fmt.Println(next(), next(), next())

	double := func(n int) int { return n * 2 }
	fmt.Println(Map([]int{1, 2, 3}, double))

	fmt.Println(Sum(1, 2, 3, 4))
	fmt.Println(Fibonacci(10))
}
