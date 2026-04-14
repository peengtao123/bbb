# Go 性能优化完全指南

## 📊 目录
1. [性能分析工具](#性能分析工具)
2. [内存管理优化](#内存管理优化)
3. [GC 调优](#gc-调优)
4. [并发优化](#并发优化)
5. [代码级优化](#代码级优化)
6. [实战案例](#实战案例)

---

## 🔍 性能分析工具

### pprof 使用流程

#### 1. CPU Profiling
```bash
# 方式1: 生成profile文件
go run profiling_demo.go
go tool pprof cpu.prof

# 方式2: HTTP接口（生产环境推荐）
# 在代码中导入 _ "net/http/pprof"
curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof cpu.prof
```

**常用命令：**
```
(pprof) top 10              # 显示前10个最耗CPU的函数
(pprof) top -cum            # 按累计时间排序
(pprof) list main           # 查看main函数详细信息
(pprof) web                 # 生成可视化图表（需要graphviz）
(pprof) pdf                 # 生成PDF报告
```

#### 2. Memory Profiling
```bash
# 堆内存分析
curl http://localhost:6060/debug/pprof/heap > heap.prof
go tool pprof heap.prof

# 常用视图
(pprof) top -alloc_space    # 按分配空间排序（包含已释放）
(pprof) top -inuse_space    # 按当前使用空间排序
(pprof) top -alloc_objects  # 按分配对象数排序
(pprof) top -inuse_objects  # 按当前使用对象数排序
```

#### 3. Goroutine Profiling
```bash
curl http://localhost:6060/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
(pprof) list                # 查看所有goroutine堆栈
```

#### 4. Block Profiling（锁竞争分析）
```bash
# 需要在代码中启用
runtime.SetBlockProfileRate(1)

curl http://localhost:6060/debug/pprof/block > block.prof
go tool pprof block.prof
```

#### 5. Mutex Profiling（互斥锁分析）
```bash
# 需要在代码中启用
runtime.SetMutexProfileFraction(1)

curl http://localhost:6060/debug/pprof/mutex > mutex.prof
go tool pprof mutex.prof
```

---

## 💾 内存管理优化

### 1. Slice 优化

```go
// ❌ 糟糕：频繁扩容
var nums []int
for i := 0; i < 1000000; i++ {
    nums = append(nums, i)
}

// ✅ 优秀：预分配容量
nums := make([]int, 0, 1000000)
for i := 0; i < 1000000; i++ {
    nums = append(nums, i)
}

// 性能提升：5-10倍
```

### 2. Map 优化

```go
// ❌ 糟糕：未预分配
m := make(map[string]int)

// ✅ 优秀：预分配bucket
m := make(map[string]int, 10000)
```

### 3. 字符串拼接

```go
// ❌ 糟糕：O(n²) 复杂度
result := ""
for i := 0; i < 10000; i++ {
    result += "item"
}

// ✅ 优秀：O(n) 复杂度
var builder strings.Builder
builder.Grow(50000) // 预分配
for i := 0; i < 10000; i++ {
    builder.WriteString("item")
}
result := builder.String()

// 性能提升：100-1000倍
```

### 4. 对象池（sync.Pool）

```go
var bufferPool = &sync.Pool{
    New: func() interface{} {
        return &Buffer{Data: make([]byte, 4096)}
    },
}

// 使用
buf := bufferPool.Get().(*Buffer)
// ... 使用 buf ...
bufferPool.Put(buf) // 归还

// 适用场景：
// - HTTP请求处理
// - 数据库连接
// - 序列化/反序列化缓冲区
// - 频繁创建销毁的对象
```

### 5. 减少内存分配

```go
// ❌ 避免不必要的转换
str := string(byteSlice)  // 会复制数据

// ✅ 如果可能，直接使用[]byte
func process(data []byte) {
    // 直接处理
}

// ✅ 使用unsafe避免复制（谨慎使用）
str := *(*string)(unsafe.Pointer(&byteSlice))
```

---

## ♻️ GC 调优

### GOGC 参数

```bash
# 环境变量设置（推荐）
export GOGC=100    # 默认值
export GOGC=50     # 更频繁GC，降低内存占用
export GOGC=200    # 减少GC频率，提高吞吐量
export GOGC=off    # 禁用自动GC

# 代码中设置
debug.SetGCPercent(100)
```

### 选择策略

| 场景 | GOGC值 | 说明 |
|------|--------|------|
| Web服务（低延迟） | 50-100 | 减少STW时间 |
| 批处理（高吞吐） | 200-400 | 减少GC开销 |
| 内存受限 | 50 | 严格控制内存 |
| CPU密集 | 100-200 | 平衡GC和计算 |

### 监控GC指标

```go
var stats runtime.MemStats
runtime.ReadMemStats(&stats)

// 关键指标
fmt.Printf("Alloc: %v MB\n", stats.Alloc/1024/1024)
fmt.Printf("NumGC: %v\n", stats.NumGC)
fmt.Printf("GCCPUFraction: %.4f\n", stats.GCCPUFraction)
fmt.Printf("PauseTotalNs: %v ns\n", stats.PauseTotalNs)
```

**优化目标：**
- GCCPUFraction < 0.05 (GC占用CPU < 5%)
- PauseTotalNs / NumGC < 1ms (平均暂停 < 1ms)

### GC 调优步骤

1. **基准测试**：记录当前性能
2. **Profiling**：找出内存热点
3. **优化分配**：减少不必要的内存分配
4. **调整GOGC**：根据应用场景调整
5. **验证效果**：对比优化前后指标

---

## ⚡ 并发优化

### 1. Goroutine 最佳实践

```go
// ✅ 使用context控制生命周期
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

go func() {
    select {
    case result := <-doWork():
        handle(result)
    case <-ctx.Done():
        return
    }
}()

// ❌ 避免goroutine泄漏
go func() {
    ch <- result  // 如果没有人读取，会永久阻塞
}()
```

### 2. Channel 优化

```go
// ✅ 使用缓冲channel减少阻塞
ch := make(chan int, 100)

// ✅ 及时关闭channel
close(ch)

// ✅ 使用select避免死锁
select {
case ch <- data:
case <-time.After(time.Second):
    log.Println("timeout")
}
```

### 3. 同步原语选择

| 场景 | 推荐工具 |
|------|---------|
| 等待多个goroutine完成 | sync.WaitGroup |
| 只执行一次初始化 | sync.Once |
| 保护共享资源 | sync.Mutex / sync.RWMutex |
| 条件等待 | sync.Cond |
| 原子操作 | atomic包 |

```go
// 示例：WaitGroup
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        doWork(id)
    }(i)
}
wg.Wait()

// 示例：Once
var once sync.Once
once.Do(func() {
    initDatabase()
})
```

---

## 🚀 代码级优化

### 1. 避免不必要的接口调用

```go
// ❌ 接口调用有额外开销
type Calculator interface {
    Add(a, b int) int
}

// ✅ 直接使用具体类型
type IntCalculator struct{}
func (c IntCalculator) Add(a, b int) int {
    return a + b
}
```

### 2. 值传递 vs 指针传递

```go
// 小结构体（<= 几个字段）：值传递更快
type Point struct {
    X, Y int
}
func process(p Point) { }  // ✅

// 大结构体：指针传递
type LargeStruct struct {
    Data [1024]byte
}
func process(p *LargeStruct) { }  // ✅
```

### 3. 减少反射使用

```go
// ❌ 反射很慢
value := reflect.ValueOf(obj)

// ✅ 使用类型断言或泛型（Go 1.18+）
func process[T any](data T) { }
```

### 4. 内联优化

```go
// ✅ 小函数会被编译器自动内联
func add(a, b int) int {
    return a + b
}

// 查看内联情况
go build -gcflags="-m" main.go
```

### 5. 循环优化

```go
// ✅ 将不变的计算移到循环外
length := len(items)  // 不要每次迭代都调用len()
for i := 0; i < length; i++ {
    // ...
}

// ✅ 使用局部变量
sum := 0
for _, v := range items {
    sum += v  // 局部变量比全局变量快
}
```

---

## 📈 实战案例

### 案例1: Web服务器优化

```go
// 优化前
func handler(w http.ResponseWriter, r *http.Request) {
    data := queryDatabase()
    json.NewEncoder(w).Encode(data)
}

// 优化后
var bufferPool = &sync.Pool{
    New: func() interface{} {
        return bytes.NewBuffer(make([]byte, 0, 4096))
    },
}

func handler(w http.ResponseWriter, r *http.Request) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer bufferPool.Put(buf)
    buf.Reset()
    
    data := queryDatabase()
    json.NewEncoder(buf).Encode(data)
    
    w.Header().Set("Content-Type", "application/json")
    w.Write(buf.Bytes())
}
```

### 案例2: 数据处理管道

```go
// 使用worker pool限制并发
func workerPool(jobs <-chan Job, results chan<- Result, numWorkers int) {
    var wg sync.WaitGroup
    
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }
    
    wg.Wait()
    close(results)
}
```

---

## 🛠️ 性能测试命令

```bash
# 运行基准测试
go test -bench=. -benchmem

# 详细输出
go test -bench=. -benchmem -v

# 指定测试时间
go test -bench=. -benchtime=10s

# CPU profiling
go test -bench=. -cpuprofile=cpu.prof

# Memory profiling
go test -bench=. -memprofile=mem.prof

# 比较两次测试结果
benchstat old.txt new.txt
```

---

## 📚 学习资源

- [Go Performance Measurements](https://go.dev/doc/diagnostics)
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog - Profiling](https://go.dev/blog/pprof)

---

## ✅ 性能优化检查清单

- [ ] 使用pprof分析性能瓶颈
- [ ] 预分配slice和map容量
- [ ] 使用strings.Builder拼接字符串
- [ ] 使用sync.Pool复用对象
- [ ] 避免goroutine泄漏
- [ ] 合理设置GOGC参数
- [ ] 监控GC指标
- [ ] 减少不必要的内存分配
- [ ] 使用缓冲channel
- [ ] 避免过度使用接口和反射
- [ ] 编写基准测试
- [ ] 定期进行性能回归测试

---

**记住：先测量，再优化！** 不要凭直觉优化，要用数据说话。
