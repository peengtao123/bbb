package main

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"
)

// ============================================
// 1. 内存管理优化技巧
// ============================================

// ❌ 糟糕的做法：频繁分配小对象
func badMemoryUsage() {
	for i := 0; i < 1000000; i++ {
		// 每次循环都创建新的slice
		data := make([]int, 100)
		_ = data
	}
}

// ✅ 好的做法：预分配和复用
func goodMemoryUsage() {
	// 预分配容量，避免多次扩容
	data := make([]int, 0, 1000000*100)

	// 或者使用sync.Pool复用对象
	pool := &sync.Pool{
		New: func() interface{} {
			return make([]int, 100)
		},
	}

	for i := 0; i < 1000000; i++ {
		obj := pool.Get().([]int)
		// 使用obj...
		pool.Put(obj) // 放回池中复用
	}
	_ = data
}

// ❌ 糟糕的做法：字符串拼接
func badStringConcat() string {
	result := ""
	for i := 0; i < 10000; i++ {
		result += fmt.Sprintf("item_%d,", i)
	}
	return result
}

// ✅ 好的做法：使用strings.Builder
func goodStringConcat() string {
	var builder strings.Builder
	builder.Grow(10000 * 10) // 预分配容量

	for i := 0; i < 10000; i++ {
		fmt.Fprintf(&builder, "item_%d,", i)
	}
	return builder.String()
}

// ============================================
// 2. Slice 优化技巧
// ============================================

// ❌ 糟糕的做法：append导致多次扩容
func badSliceUsage() []int {
	var nums []int
	for i := 0; i < 1000000; i++ {
		nums = append(nums, i) // 可能触发多次内存重新分配
	}
	return nums
}

// ✅ 好的做法：预分配容量
func goodSliceUsage() []int {
	nums := make([]int, 0, 1000000) // 预分配容量
	for i := 0; i < 1000000; i++ {
		nums = append(nums, i)
	}
	return nums
}

// ============================================
// 3. Map 优化技巧
// ============================================

// ❌ 糟糕的做法：未预分配map容量
func badMapUsage() map[int]string {
	m := make(map[int]string)
	for i := 0; i < 1000000; i++ {
		m[i] = fmt.Sprintf("value_%d", i)
	}
	return m
}

// ✅ 好的做法：预分配map容量
func goodMapUsage() map[int]string {
	m := make(map[int]string, 1000000) // 预分配bucket
	for i := 0; i < 1000000; i++ {
		m[i] = fmt.Sprintf("value_%d", i)
	}
	return m
}

// ============================================
// 4. 减少GC压力
// ============================================

// ❌ 糟糕的做法：创建大量短生命周期对象
func badGCPressure() {
	for i := 0; i < 1000000; i++ {
		obj := &SomeStruct{
			Data: make([]byte, 1024),
		}
		_ = obj
	}
}

type SomeStruct struct {
	Data []byte
}

// ✅ 好的做法：对象池复用
var structPool = sync.Pool{
	New: func() interface{} {
		return &SomeStruct{
			Data: make([]byte, 1024),
		}
	},
}

func goodGCPressure() {
	for i := 0; i < 1000000; i++ {
		obj := structPool.Get().(*SomeStruct)
		// 使用obj...
		structPool.Put(obj) // 归还到池中
	}
}

// ============================================
// 5. 并发优化
// ============================================

// ❌ 糟糕的做法：goroutine泄漏
func badGoroutine() {
	ch := make(chan int)
	go func() {
		time.Sleep(time.Second)
		ch <- 1
	}()
	// 如果没有人读取ch，goroutine会一直存在
}

// ✅ 好的做法：使用context控制生命周期
func goodGoroutine() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	ch := make(chan int, 1) // 缓冲channel
	go func() {
		select {
		case ch <- 1:
		case <-ctx.Done():
			return
		}
	}()

	select {
	case result := <-ch:
		fmt.Println(result)
	case <-ctx.Done():
		fmt.Println("timeout")
	}
}

// ============================================
// 6. GC调优参数
// ============================================

func tuneGC() {
	// 设置GOGC环境变量（默认100）
	// GOGC=50  => 更频繁的GC，更低内存占用
	// GOGC=200 => 更少的GC，更高内存占用

	// 在代码中设置（不推荐，建议用环境变量）
	debug.SetGCPercent(100)

	// 查看当前GC统计
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Printf("Alloc = %v MB\n", stats.Alloc/1024/1024)
	fmt.Printf("TotalAlloc = %v MB\n", stats.TotalAlloc/1024/1024)
	fmt.Printf("Sys = %v MB\n", stats.Sys/1024/1024)
	fmt.Printf("NumGC = %v\n", stats.NumGC)
	fmt.Printf("GCCPUFraction = %v\n", stats.GCCPUFraction)
}

// ============================================
// 7. 基准测试示例
// ============================================

// 运行: go test -bench=. -benchmem
func BenchmarkBadSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		badSliceUsage()
	}
}

func BenchmarkGoodSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		goodSliceUsage()
	}
}

func BenchmarkBadStringConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		badStringConcat()
	}
}

func BenchmarkGoodStringConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		goodStringConcat()
	}
}

func main() {
	fmt.Println("=== Go Performance Optimization Demo ===")
	fmt.Println()

	// 打印GC统计信息
	tuneGC()

	fmt.Println("\n✅ 性能优化要点:")
	fmt.Println("1. 预分配slice和map容量")
	fmt.Println("2. 使用sync.Pool复用对象")
	fmt.Println("3. 使用strings.Builder拼接字符串")
	fmt.Println("4. 避免goroutine泄漏")
	fmt.Println("5. 合理设置GOGC参数")
	fmt.Println("6. 使用pprof分析性能瓶颈")
}
