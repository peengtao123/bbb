# Go 性能优化速查卡

## 🔥 Top 10 优化技巧（按收益排序）

| # | 优化技巧 | 收益 | 难度 |
|---|---------|------|------|
| 1 | strings.Builder 替代 += | 80-100x | ⭐ |
| 2 | 预分配 slice 容量 | 4-10x | ⭐ |
| 3 | 预分配 map 容量 | 2-3x | ⭐ |
| 4 | 减少不必要的内存分配 | 2-5x | ⭐⭐ |
| 5 | sync.Pool 对象复用 | 2-10x | ⭐⭐ |
| 6 | 避免 goroutine 泄漏 | 稳定性 | ⭐⭐ |
| 7 | 使用缓冲 channel | 1.5-3x | ⭐⭐ |
| 8 | 合理设置 GOGC | 1.5-2x | ⭐⭐ |
| 9 | 减少接口调用 | 1.2-1.5x | ⭐⭐⭐ |
| 10 | 值传递小结构体 | 1.1-1.3x | ⭐⭐⭐ |

---

## 📝 代码对比速查

### Slice 预分配
```go
// ❌ Bad
var s []int
for i := 0; i < n; i++ {
    s = append(s, i)
}

// ✅ Good
s := make([]int, 0, n)
for i := 0; i < n; i++ {
    s = append(s, i)
}
```

### 字符串拼接
```go
// ❌ Bad
result := ""
for _, s := range items {
    result += s
}

// ✅ Good
var b strings.Builder
b.Grow(totalSize)
for _, s := range items {
    b.WriteString(s)
}
result := b.String()
```

### Map 预分配
```go
// ❌ Bad
m := make(map[string]int)

// ✅ Good
m := make(map[string]int, expectedSize)
```

### 对象池
```go
var pool = &sync.Pool{
    New: func() interface{} {
        return &MyObject{Data: make([]byte, 1024)}
    },
}

obj := pool.Get().(*MyObject)
// use obj
pool.Put(obj)
```

---

## 🔍 pprof 命令速查

### CPU Profiling
```bash
# 生成profile
go tool pprof cpu.prof

# 常用命令
(pprof) top 10           # Top 10函数
(pprof) list main        # 查看main函数
(pprof) web              # 可视化图表
```

### Memory Profiling
```bash
go tool pprof heap.prof

(pprof) top -alloc_space   # 按分配空间
(pprof) top -inuse_space   # 按使用空间
```

### HTTP Profiling
```bash
# 启动pprof服务器
import _ "net/http/pprof"

# 采集数据
curl localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
curl localhost:6060/debug/pprof/heap > heap.prof
```

---

## ⚙️ GOGC 调优指南

```bash
# 环境变量
export GOGC=100    # 默认
export GOGC=50     # 低延迟
export GOGC=200    # 高吞吐
export GOGC=off    # 手动GC

# 代码设置
debug.SetGCPercent(100)
```

**选择建议：**
- Web服务：50-100
- 批处理：200-400
- 实时系统：50
- 内存受限：50

---

## 📊 性能指标目标

| 指标 | Web服务 | 批处理 | 实时系统 |
|------|---------|--------|----------|
| P99延迟 | <100ms | - | <10ms |
| QPS | >1000 | - | - |
| GC暂停 | <1ms | <10ms | <100μs |
| CPU使用 | <70% | <90% | <50% |
| GCCPUFraction | <0.05 | <0.1 | <0.02 |

---

## 🚫 常见错误

### ❌ Goroutine 泄漏
```go
ch := make(chan int)
go func() { ch <- 1 }()  // 没人读取，永久阻塞
```

### ✅ 正确做法
```go
ch := make(chan int, 1)  // 缓冲channel
ctx, cancel := context.WithTimeout(ctx, time.Second)
defer cancel()

go func() {
    select {
    case ch <- 1:
    case <-ctx.Done():
        return
    }
}()
```

---

## 🛠️ 测试命令

```bash
# 基准测试
go test -bench=. -benchmem

# CPU profiling
go test -bench=. -cpuprofile=cpu.prof

# Memory profiling  
go test -bench=. -memprofile=mem.prof

# 对比结果
benchstat old.txt new.txt
```

---

## 💡 黄金法则

1. **先测量，再优化** - 用pprof找瓶颈
2. **优化最热的路径** - 80/20原则
3. **保持代码可读性** - 不要过度优化
4. **写基准测试** - 防止性能回归
5. **持续监控** - 生产环境也要监控

---

## 📚 快速链接

- [完整指南](PERFORMANCE_OPTIMIZATION_GUIDE.md)
- [测试结果](PERFORMANCE_SUMMARY.md)
- [示例代码](performance_optimization.go)
- [GC调优](gc_tuning_guide.go)
- [Profiling示例](profiling_demo.go)

---

**打印这张卡片，放在桌面上随时参考！** 📌
