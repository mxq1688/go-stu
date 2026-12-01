// 演示 goroutine、channel、select 和基于 channel 的消息队列。
package main

import (
	"fmt"
	"sort"
	"sync"
)

// SumConcurrent 用 workers 个 goroutine 分片计算 nums 的和。
func SumConcurrent(nums []int, workers int) int {
	if len(nums) == 0 {
		return 0
	}
	if workers <= 0 {
		workers = 1
	}

	size := (len(nums) + workers - 1) / workers
	var chunks [][]int
	for start := 0; start < len(nums); start += size {
		end := start + size
		if end > len(nums) {
			end = len(nums)
		}
		chunks = append(chunks, nums[start:end])
	}

	jobs := make(chan []int)
	results := make(chan int, len(chunks))

	for i := 0; i < workers; i++ {
		go func() {
			for part := range jobs {
				sum := 0
				for _, n := range part {
					sum += n
				}
				results <- sum
			}
		}()
	}

	for _, part := range chunks {
		jobs <- part
	}
	close(jobs)

	total := 0
	for range chunks {
		total += <-results
	}
	return total
}

// Generator 返回一个产生 0 到 n-1 的只读通道。
func Generator(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- i
		}
	}()
	return ch
}

// Merge 把多个通道合并成一个，全部关闭后关闭结果通道。
func Merge(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	wg.Add(len(chans))
	for _, ch := range chans {
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(ch)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// Queue 是基于带缓冲 channel 的简单消息队列。
type Queue struct {
	ch chan string
}

// NewQueue 创建容量为 size 的队列。
func NewQueue(size int) *Queue {
	return &Queue{ch: make(chan string, size)}
}

// Push 非阻塞入队，队列已满时返回 false。
func (q *Queue) Push(s string) bool {
	select {
	case q.ch <- s:
		return true
	default:
		return false
	}
}

// Pop 非阻塞出队，队列为空时返回 false。
func (q *Queue) Pop() (string, bool) {
	select {
	case s := <-q.ch:
		return s, true
	default:
		return "", false
	}
}

func main() {
	nums := make([]int, 100)
	for i := range nums {
		nums[i] = i + 1
	}
	fmt.Println(SumConcurrent(nums, 4))

	sum := 0
	for v := range Generator(5) {
		sum += v
	}
	fmt.Println(sum)

	merged := Merge(Generator(3), Generator(3))
	var got []int
	for v := range merged {
		got = append(got, v)
	}
	sort.Ints(got)
	fmt.Println(got)

	q := NewQueue(1)
	fmt.Println(q.Push("a"), q.Push("b"))

	v, ok := q.Pop()
	fmt.Println(v, ok)

	_, empty := q.Pop()
	fmt.Println(empty)
}
