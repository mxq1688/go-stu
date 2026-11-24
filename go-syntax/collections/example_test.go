package collections_test

import (
	"fmt"

	"go-syntax/collections"
)

func ExampleReverse() {
	fmt.Println(collections.Reverse([]int{1, 2, 3, 4}))
	// Output: [4 3 2 1]
}

func ExampleDedup() {
	fmt.Println(collections.Dedup([]string{"go", "sql", "go", "rust"}))
	// Output: [go sql rust]
}

func ExampleWordCount() {
	fmt.Println(collections.WordCount("go go learn"))
	// Output: map[go:2 learn:1]
}

func ExampleHashMap() {
	m := collections.NewHashMap(8)
	m.Put("a", "1")
	m.Put("b", "2")
	m.Put("a", "3")

	v, ok := m.Get("a")
	fmt.Println(v, ok, m.Len())

	_, missing := m.Get("x")
	fmt.Println(missing)
	// Output:
	// 3 true 2
	// false
}
