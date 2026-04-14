package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// ============================================
// GC 调优完整指南
// ============================================

// 1. 理解GOGC参数
func explainGOGC() {
	fmt.Println("=== GOGC 参数说明 ===")
	fmt.Println("GOGC控制GC触发频率，默认值为100")
	fmt.Println("- GOGC=50:  堆增长50%时触发GC（更频繁，内存占用低）")
	fmt.Println("- GOGC=100: 堆增长100%时触发GC（默认值）")
	fmt.Println("- GOGC=200: 堆增长200%时触发GC（更少，内存占用高）")
	fmt.Println("- GOGC=off: 禁用自动GC（需要手动调用runtime.GC()）")
	fmt.Println()
}

// 2. 监控GC性能
func monitorGC() {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	fmt.Println("=== GC 统计信息 ===")
	fmt.Printf("Alloc:        %v MB (当前分配的堆对象)\n", stats.Alloc/1024/1024)
	fmt.Printf("TotalAlloc:   %v MB (累计分配的堆对象)\n", stats.TotalAlloc/1024/1024)
	fmt.Printf("Sys:          %v MB (从系统获取的内存)\n", stats.Sys/1024/1024)
	fmt.Printf("Lookups:      %v (指针查找次数)\n", stats.Lookups)
	fmt.Printf("Mallocs:      %v (分配次数)\n", stats.Mallocs)
	fmt.Printf("Frees:        %v (释放次数)\n", stats.Frees)
	fmt.Println()

	fmt.Printf("HeapAlloc:    %v MB (堆对象占用)\n", stats.HeapAlloc/1024/1024)
	fmt.Printf("HeapSys:      %v MB (堆从系统获取)\n", stats.HeapSys/1024/1024)
	fmt.Printf("HeapIdle:     %v MB (空闲span)\n", stats.HeapIdle/1024/1024)
	fmt.Printf("HeapInuse:    %v MB (使用中的span)\n", stats.HeapInuse/1024/1024)
	fmt.Printf("HeapReleased: %v MB (返回给OS的内存)\n", stats.HeapReleased/1024/1024)
	fmt.Printf("HeapObjects:  %v (堆对象数量)\n", stats.HeapObjects)
	fmt.Println()

	fmt.Printf("NumGC:        %v (GC执行次数)\n", stats.NumGC)
	fmt.Printf("GCCPUFraction: %.4f (GC占用CPU比例)\n", stats.GCCPUFraction)
	fmt.Printf("PauseTotalNs: %v ns (总暂停时间)\n", stats.PauseTotalNs)

	if stats.NumGC > 0 {
		avgPause := stats.PauseTotalNs / uint64(stats.NumGC)
		fmt.Printf("AvgPause:     %v ns (平均暂停时间)\n", avgPause)
	}
	fmt.Println()
}

// 3. 设置GC参数
func configureGC() {
	fmt.Println("=== 配置 GC 参数 ===")

	// 方法1: 通过环境变量（推荐）
	// export GOGC=100

	// 方法2: 在代码中设置
	oldPercent := debug.SetGCPercent(100)
	fmt.Printf("旧GC百分比: %d, 新GC百分比: 100\n", oldPercent)

	// 方法3: 设置内存限制（Go 1.19+）
	// debug.SetMemoryLimit(1024 * 1024 * 1024) // 1GB

	fmt.Println()
}

// 4. 模拟不同GOGC值的效果
func simulateDifferentGOGC() {
	fmt.Println("=== 模拟不同 GOGC 值 ===")

	gogcValues := []int{50, 100, 200}

	for _, gogc := range gogcValues {
		debug.SetGCPercent(gogc)

		startTime := time.Now()
		var totalAlloc uint64

		// 模拟工作负载
		for i := 0; i < 100; i++ {
			data := make([]byte, 1024*1024) // 每次分配1MB
			_ = data
			totalAlloc += 1024 * 1024

			if i%10 == 0 {
				runtime.GC() // 手动触发GC
			}
		}

		elapsed := time.Since(startTime)

		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)

		fmt.Printf("GOGC=%3d | 耗时: %v | GC次数: %d | 平均暂停: %v ns\n",
			gogc,
			elapsed,
			stats.NumGC,
			stats.PauseTotalNs/uint64(stats.NumGC),
		)
	}
	fmt.Println()
}

// 5. 减少GC压力的最佳实践
func gcBestPractices() {
	fmt.Println("=== GC 优化最佳实践 ===")

	fmt.Println("\n✅ 1. 对象复用 - 使用 sync.Pool")
	fmt.Println("   适用场景：频繁创建销毁的对象")
	fmt.Println("   示例：HTTP请求处理、数据库连接")

	fmt.Println("\n✅ 2. 预分配容量")
	fmt.Println("   避免slice/map频繁扩容导致的内存重新分配")
	fmt.Println("   make([]int, 0, 1000) 而不是 make([]int, 0)")

	fmt.Println("\n✅ 3. 减少指针使用")
	fmt.Println("   指针会增加GC扫描负担")
	fmt.Println("   小结构体直接传递值，不要用指针")

	fmt.Println("\n✅ 4. 及时释放大对象")
	fmt.Println("   将不再使用的大对象设为nil")
	fmt.Println("   largeData = nil")

	fmt.Println("\n✅ 5. 使用值类型而非引用类型")
	fmt.Println("   对于小数据，值类型更高效")

	fmt.Println("\n✅ 6. 避免finalizer")
	fmt.Println("   runtime.SetFinalizer会影响GC性能")

	fmt.Println("\n✅ 7. 合理设置GOGC")
	fmt.Println("   CPU敏感应用: GOGC=50-100")
	fmt.Println("   内存敏感应用: GOGC=100-200")
	fmt.Println("   批处理任务: GOGC=200+")

	fmt.Println()
}

// 6. sync.Pool 示例
func demonstrateSyncPool() {
	fmt.Println("=== sync.Pool 示例 ===")

	type Buffer struct {
		Data []byte
	}

	// 创建对象池
	bufferPool := &sync.Pool{
		New: func() interface{} {
			return &Buffer{
				Data: make([]byte, 4096),
			}
		},
	}

	startTime := time.Now()

	// 使用对象池
	for i := 0; i < 100000; i++ {
		buf := bufferPool.Get().(*Buffer)
		// 使用buf...
		buf.Data[0] = byte(i)
		bufferPool.Put(buf) // 归还到池中
	}

	withPool := time.Since(startTime)

	// 不使用对象池
	startTime = time.Now()
	for i := 0; i < 100000; i++ {
		buf := &Buffer{
			Data: make([]byte, 4096),
		}
		buf.Data[0] = byte(i)
		_ = buf
	}

	withoutPool := time.Since(startTime)

	fmt.Printf("使用sync.Pool:    %v\n", withPool)
	fmt.Printf("不使用sync.Pool:  %v\n", withoutPool)
	fmt.Printf("性能提升:         %.2fx\n", float64(withoutPool)/float64(withPool))
	fmt.Println()
}

// 7. 内存泄漏检测
func detectMemoryLeaks() {
	fmt.Println("=== 内存泄漏检测 ===")

	var stats1, stats2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&stats1)

	// 模拟可能的内存泄漏
	leakedData := make([][]byte, 0)
	for i := 0; i < 1000; i++ {
		data := make([]byte, 1024*1024) // 每个1MB
		leakedData = append(leakedData, data)
	}

	runtime.GC()
	runtime.ReadMemStats(&stats2)

	allocDiff := int64(stats2.Alloc) - int64(stats1.Alloc)
	fmt.Printf("内存增长: %v MB\n", allocDiff/1024/1024)

	if allocDiff > 10*1024*1024 { // 超过10MB
		fmt.Println("⚠️  警告：检测到可能的内存泄漏！")
	} else {
		fmt.Println("✅ 内存使用正常")
	}

	// 修复：释放内存
	leakedData = nil
	runtime.GC()

	var stats3 runtime.MemStats
	runtime.ReadMemStats(&stats3)
	fmt.Printf("释放后内存: %v MB\n", stats3.Alloc/1024/1024)
	fmt.Println()
}

// 8. 性能分析命令速查
func profilingCommands() {
	fmt.Println("=== pprof 命令速查 ===")
	fmt.Println()
	fmt.Println("📊 CPU Profiling:")
	fmt.Println("   go tool pprof cpu.prof")
	fmt.Println("   (pprof) top 10          # 显示前10个最耗CPU的函数")
	fmt.Println("   (pprof) list main       # 查看main函数的详细信息")
	fmt.Println("   (pprof) web             # 生成可视化图表")
	fmt.Println()
	fmt.Println("📊 Memory Profiling:")
	fmt.Println("   go tool pprof mem.prof")
	fmt.Println("   (pprof) top -alloc_space  # 按分配空间排序")
	fmt.Println("   (pprof) top -inuse_space  # 按使用空间排序")
	fmt.Println()
	fmt.Println("📊 HTTP Profiling:")
	fmt.Println("   curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof")
	fmt.Println("   curl http://localhost:6060/debug/pprof/heap > heap.prof")
	fmt.Println()
	fmt.Println("📊 Goroutine Profiling:")
	fmt.Println("   curl http://localhost:6060/debug/pprof/goroutine > goroutine.prof")
	fmt.Println("   go tool pprof goroutine.prof")
	fmt.Println()
	fmt.Println("📊 Block Profiling:")
	fmt.Println("   curl http://localhost:6060/debug/pprof/block > block.prof")
	fmt.Println()
}

func main() {
	fmt.Println("========================================")
	fmt.Println("   Go GC 调优完整指南")
	fmt.Println("========================================\n")

	// 1. 解释GOGC
	explainGOGC()

	// 2. 配置GC
	configureGC()

	// 3. 监控GC
	monitorGC()

	// 4. 最佳实践
	gcBestPractices()

	// 5. sync.Pool演示
	demonstrateSyncPool()

	// 6. 内存泄漏检测
	detectMemoryLeaks()

	// 7. pprof命令
	profilingCommands()

	fmt.Println("\n========================================")
	fmt.Println("   学习完成！开始优化你的Go应用吧！")
	fmt.Println("========================================")
}
