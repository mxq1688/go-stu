// 演示变量、常量、iota 和控制流。
package main

import "fmt"

// Level 是自定义类型，用来挂下面三个枚举常量。
type Level int

// iota 是 const 块内每行 +1 的计数器，从 0 开始。
// 同一行后面的常量没写值时，自动继承上一行的类型和表达式（这里就是 iota）。
const (
	LevelLow  Level = iota // 0
	LevelMid               // 1（iota 自动 +1）
	LevelHigh              // 2
)

// String 让 Level 实现 fmt.Stringer。
func (l Level) String() string {
	switch l {
	case LevelLow:
		return "low"
	case LevelMid:
		return "mid"
	case LevelHigh:
		return "high"
	default:
		return "unknown"
	}
}

// Classify 根据分数返回等级。
func Classify(score int) Level {
	switch {
	case score >= 80:
		return LevelHigh
	case score >= 60:
		return LevelMid
	default:
		return LevelLow
	}
}

// SumTo 返回 1 到 n 的累加和。
func SumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// FizzBuzz 返回 1 到 n 的 FizzBuzz 序列。
func FizzBuzz(n int) []string {
	out := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			out = append(out, "FizzBuzz")
		case i%3 == 0:
			out = append(out, "Fizz")
		case i%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, fmt.Sprint(i))
		}
	}
	return out
}

func main() {
	for _, score := range []int{85, 65, 30} {
		fmt.Println(score, Classify(score))
	}
	fmt.Println(SumTo(10))
	fmt.Println(FizzBuzz(15))
}
