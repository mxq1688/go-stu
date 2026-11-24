package concurrency_test

import (
	"fmt"
	"sort"

	"go-syntax/concurrency"
)

func ExampleSumConcurrent() {
	nums := make([]int, 100)
	for i := range nums {
		nums[i] = i + 1
	}
	fmt.Println(concurrency.SumConcurrent(nums, 4))
	// Output: 5050
}

func ExampleGenerator() {
	sum := 0
	for v := range concurrency.Generator(5) {
		sum += v
	}
	fmt.Println(sum)
	// Output: 10
}

func ExampleMerge() {
	merged := concurrency.Merge(concurrency.Generator(3), concurrency.Generator(3))

	var got []int
	for v := range merged {
		got = append(got, v)
	}
	sort.Ints(got)
	fmt.Println(got)
	// Output: [0 0 1 1 2 2]
}

func ExampleQueue() {
	q := concurrency.NewQueue(1)
	fmt.Println(q.Push("a"), q.Push("b"))

	v, ok := q.Pop()
	fmt.Println(v, ok)

	_, empty := q.Pop()
	fmt.Println(empty)
	// Output:
	// true false
	// a true
	// false
}
