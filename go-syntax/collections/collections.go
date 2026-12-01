// 演示数组、切片、map 和手写哈希表。
package main

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// Reverse 返回 nums 的反转副本，不修改原切片。
func Reverse(nums []int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		out[len(nums)-1-i] = n
	}
	return out
}

// Dedup 按首次出现顺序对 items 去重。
func Dedup(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

// WordCount 统计文本中每个单词出现的次数。
func WordCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(text) {
		counts[word]++
	}
	return counts
}

// HashMap 是使用拉链法解决冲突的简单哈希表。
type HashMap struct {
	buckets [][]entry
}

type entry struct {
	key   string
	value string
}

// NewHashMap 创建一个包含 buckets 个桶的哈希表。
func NewHashMap(buckets int) *HashMap {
	if buckets <= 0 {
		buckets = 8
	}
	return &HashMap{buckets: make([][]entry, buckets)}
}

func (m *HashMap) index(key string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return int(h.Sum32()) % len(m.buckets)
}

// Put 写入键值对，键已存在时更新值。
func (m *HashMap) Put(key, value string) {
	i := m.index(key)
	for j := range m.buckets[i] {
		if m.buckets[i][j].key == key {
			m.buckets[i][j].value = value
			return
		}
	}
	m.buckets[i] = append(m.buckets[i], entry{key: key, value: value})
}

// Get 读取键对应的值，第二个返回值表示是否存在。
func (m *HashMap) Get(key string) (string, bool) {
	for _, e := range m.buckets[m.index(key)] {
		if e.key == key {
			return e.value, true
		}
	}
	return "", false
}

// Len 返回键值对数量。
func (m *HashMap) Len() int {
	n := 0
	for _, bucket := range m.buckets {
		n += len(bucket)
	}
	return n
}

func main() {
	fmt.Println(Reverse([]int{1, 2, 3, 4}))
	fmt.Println(Dedup([]string{"go", "sql", "go", "rust"}))
	fmt.Println(WordCount("go go learn"))

	m := NewHashMap(8)
	m.Put("a", "1")
	m.Put("b", "2")
	m.Put("a", "3")

	v, ok := m.Get("a")
	fmt.Println(v, ok, m.Len())

	_, missing := m.Get("x")
	fmt.Println(missing)
}
