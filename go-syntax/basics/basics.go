// Package basics 演示变量、常量、iota 和控制流。
package basics

import "fmt"

// Level 是使用 iota 定义的枚举。
type Level int

const (
	LevelLow Level = iota
	LevelMid
	LevelHigh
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
