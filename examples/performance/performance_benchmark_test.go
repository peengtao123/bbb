package main

import (
	"strings"
	"sync"
	"testing"
)

// ============================================
// 基准测试：性能优化前后对比
// ============================================

// 1. Slice 预分配 vs 不预分配
func BenchmarkSliceWithoutPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var nums []int
		for j := 0; j < 10000; j++ {
			nums = append(nums, j)
		}
		_ = nums
	}
}

func BenchmarkSliceWithPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		nums := make([]int, 0, 10000)
		for j := 0; j < 10000; j++ {
			nums = append(nums, j)
		}
		_ = nums
	}
}

// 2. 字符串拼接：+= vs strings.Builder
func BenchmarkStringConcatPlus(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result := ""
		for j := 0; j < 1000; j++ {
			result += "a"
		}
		_ = result
	}
}

func BenchmarkStringBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var builder strings.Builder
		for j := 0; j < 1000; j++ {
			builder.WriteString("a")
		}
		_ = builder.String()
	}
}

func BenchmarkStringBuilderWithGrow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var builder strings.Builder
		builder.Grow(1000) // 预分配容量
		for j := 0; j < 1000; j++ {
			builder.WriteString("a")
		}
		_ = builder.String()
	}
}

// 3. Map 预分配 vs 不预分配
func BenchmarkMapWithoutPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		m := make(map[int]string)
		for j := 0; j < 10000; j++ {
			m[j] = "value"
		}
		_ = m
	}
}

func BenchmarkMapWithPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		m := make(map[int]string, 10000)
		for j := 0; j < 10000; j++ {
			m[j] = "value"
		}
		_ = m
	}
}

// 4. sync.Pool vs 直接创建
type TestObject struct {
	Data [1024]byte
}

var objectPool = &sync.Pool{
	New: func() interface{} {
		return &TestObject{}
	},
}

func BenchmarkDirectAllocation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		obj := &TestObject{}
		obj.Data[0] = byte(i)
		_ = obj
	}
}

func BenchmarkPoolAllocation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		obj := objectPool.Get().(*TestObject)
		obj.Data[0] = byte(i)
		objectPool.Put(obj)
	}
}

// 5. 值传递 vs 指针传递（小结构体）
type SmallStruct struct {
	X int
	Y int
}

func processByValue(s SmallStruct) int {
	return s.X + s.Y
}

func processByPointer(s *SmallStruct) int {
	return s.X + s.Y
}

func BenchmarkPassByValue(b *testing.B) {
	s := SmallStruct{X: 10, Y: 20}
	for i := 0; i < b.N; i++ {
		_ = processByValue(s)
	}
}

func BenchmarkPassByPointer(b *testing.B) {
	s := &SmallStruct{X: 10, Y: 20}
	for i := 0; i < b.N; i++ {
		_ = processByPointer(s)
	}
}

// 6. for-range vs 传统for循环
func BenchmarkForRange(b *testing.B) {
	data := make([]int, 10000)
	for i := range data {
		data[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum := 0
		for _, v := range data {
			sum += v
		}
		_ = sum
	}
}

func BenchmarkTraditionalFor(b *testing.B) {
	data := make([]int, 10000)
	for i := range data {
		data[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum := 0
		for j := 0; j < len(data); j++ {
			sum += data[j]
		}
		_ = sum
	}
}

// 7. 字符串转换：string([]byte) vs 直接使用
func BenchmarkByteToString(b *testing.B) {
	data := []byte("hello world")
	for i := 0; i < b.N; i++ {
		_ = string(data)
	}
}

func BenchmarkUseBytesDirectly(b *testing.B) {
	data := []byte("hello world")
	for i := 0; i < b.N; i++ {
		_ = data
	}
}

// 8. 接口调用 vs 具体类型调用
type Calculator interface {
	Add(a, b int) int
}

type IntCalculator struct{}

func (c IntCalculator) Add(a, b int) int {
	return a + b
}

func BenchmarkInterfaceCall(b *testing.B) {
	var calc Calculator = IntCalculator{}
	for i := 0; i < b.N; i++ {
		_ = calc.Add(i, i+1)
	}
}

func BenchmarkDirectCall(b *testing.B) {
	calc := IntCalculator{}
	for i := 0; i < b.N; i++ {
		_ = calc.Add(i, i+1)
	}
}
