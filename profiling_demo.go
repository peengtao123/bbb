package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof" // 导入pprof
	"os"
	"runtime"
	"runtime/pprof"
)

// 模拟CPU密集型任务
func cpuIntensiveTask() {
	sum := 0
	for i := 0; i < 100000000; i++ {
		sum += i
	}
	fmt.Println("CPU task result:", sum)
}

// 模拟内存分配
func memoryIntensiveTask() {
	data := make([][]byte, 1000)
	for i := 0; i < 1000; i++ {
		data[i] = make([]byte, 1024*1024) // 每个1MB
		for j := range data[i] {
			data[i][j] = byte(j % 256)
		}
	}
	fmt.Println("Memory task completed, allocated ~1GB")
}

// 方式1: 通过HTTP接口进行性能分析（推荐用于生产环境）
func startHTTPProfiling() {
	go func() {
		fmt.Println("pprof server started at http://localhost:6060/debug/pprof/")
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			fmt.Printf("pprof server error: %v\n", err)
		}
	}()
}

// 方式2: 通过代码生成profile文件（推荐用于本地测试）
func generateProfileFiles() {
	// CPU profile
	cpuFile, err := os.Create("cpu.prof")
	if err != nil {
		fmt.Printf("Failed to create CPU profile: %v\n", err)
		return
	}
	defer cpuFile.Close()

	if err := pprof.StartCPUProfile(cpuFile); err != nil {
		fmt.Printf("Failed to start CPU profile: %v\n", err)
		return
	}
	defer pprof.StopCPUProfile()

	// 执行CPU密集型任务
	fmt.Println("Running CPU intensive task...")
	cpuIntensiveTask()

	// Memory profile
	memFile, err := os.Create("mem.prof")
	if err != nil {
		fmt.Printf("Failed to create memory profile: %v\n", err)
		return
	}
	defer memFile.Close()

	runtime.GC() // 强制GC，获取准确的内存快照
	if err := pprof.WriteHeapProfile(memFile); err != nil {
		fmt.Printf("Failed to write memory profile: %v\n", err)
		return
	}

	fmt.Println("Profile files generated: cpu.prof, mem.prof")
}

func main() {
	fmt.Println("=== Go Performance Profiling Demo ===\n")

	// 选择 profiling 方式
	mode := "file" // 改为 "http" 使用HTTP模式

	if mode == "http" {
		startHTTPProfiling()

		// 启动后可以在浏览器访问：
		// http://localhost:6060/debug/pprof/
		// http://localhost:6060/debug/pprof/profile?seconds=30
		// http://localhost:6060/debug/pprof/heap

		fmt.Println("Press Ctrl+C to stop")
		select {} // 阻塞等待
	} else {
		generateProfileFiles()
	}
}
