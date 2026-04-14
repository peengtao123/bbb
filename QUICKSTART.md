# 🚀 快速开始指南

## ⚠️ 重要提示

**不要在根目录直接运行 `go build` 或 `go run .`**

因为项目中有多个 `main` 函数，会导致编译错误。

---

## ✅ 正确的使用方式

### 方式1：运行根目录的 Hello World

```bash
cd /home/pt/bbb
go run test.go
```

输出：
```
Hello, World!
```

---

### 方式2：运行性能优化示例

#### 📊 pprof 性能分析

```bash
cd /home/pt/bbb/examples/profiling
go run profiling_demo.go
```

#### ⚡ 性能优化技巧

```bash
cd /home/pt/bbb/examples/performance

# 运行示例
go run performance_optimization.go

# 运行基准测试
go test -bench=. -benchmem
```

#### ♻️ GC 调优指南

```bash
cd /home/pt/bbb/examples/gc_tuning
go run gc_tuning_guide.go
```

---

## 📁 目录说明

```
/home/pt/bbb/
├── test.go                    # ✅ 可以直接运行
├── examples/                  # 📂 示例代码目录
│   ├── profiling/            # ✅ 独立的 Go 模块
│   ├── performance/          # ✅ 独立的 Go 模块
│   └── gc_tuning/            # ✅ 独立的 Go 模块
└── *.md                      # 📖 文档文件
```

**规则：**
- ✅ 根目录只有 `test.go` 可以运行
- ✅ 每个 `examples/` 子目录都是独立的模块
- ❌ 不要混合运行不同目录的代码

---

## 🎯 推荐学习路径

### 第1步：阅读文档（10分钟）

```bash
# 查看速查卡
cat CHEATSHEET.md

# 查看完整指南
cat PERFORMANCE_OPTIMIZATION_GUIDE.md
```

### 第2步：运行 GC 调优示例（5分钟）

```bash
cd examples/gc_tuning
go run gc_tuning_guide.go
```

你会看到：
- GOGC 参数说明
- GC 统计信息
- sync.Pool 性能对比（5倍提升！）

### 第3步：运行性能优化示例（10分钟）

```bash
cd ../performance
go run performance_optimization.go
```

你会看到各种优化技巧的实际效果。

### 第4步：运行基准测试（5分钟）

```bash
go test -bench=. -benchmem
```

你会看到详细的性能对比数据：
- Slice 预分配：4倍提升
- strings.Builder：80倍提升
- Map 预分配：2.8倍提升

### 第5步：学习 pprof（15分钟）

```bash
cd ../profiling
go run profiling_demo.go
go tool pprof cpu.prof
```

在 pprof 交互界面中：
```
(pprof) top 10
(pprof) list main
```

---

## 🔧 常见问题

### Q1: 为什么出现 "main redeclared" 错误？

**A:** 因为你在根目录运行了 `go build .` 或 `go run .`，Go 尝试编译所有 `.go` 文件，但其中有多个 `main` 函数。

**解决：** 进入对应的子目录运行单个示例。

### Q2: 如何查看所有示例？

**A:** 
```bash
ls examples/
# 输出：gc_tuning  performance  profiling
```

### Q3: 可以同时运行多个示例吗？

**A:** 可以，但它们在不同的终端窗口中独立运行。

### Q4: 如何清理生成的 profile 文件？

**A:**
```bash
cd examples/profiling
rm -f *.prof
```

---

## 💡 小贴士

1. **使用 Tab 补全**
   ```bash
   cd examples/p<Tab>  # 自动补全为 performance/ 或 profiling/
   ```

2. **查看文件大小**
   ```bash
   ls -lh examples/*/
   ```

3. **搜索特定内容**
   ```bash
   grep -r "sync.Pool" examples/
   ```

4. **查看最近的修改**
   ```bash
   ls -lt examples/*/
   ```

---

## 📚 下一步

完成快速开始后，继续阅读：

1. [完整优化指南](PERFORMANCE_OPTIMIZATION_GUIDE.md)
2. [测试结果分析](PERFORMANCE_SUMMARY.md)
3. [学习完成总结](LEARNING_COMPLETE.md)

---

**准备好了吗？开始你的性能优化之旅！** 🎉

```bash
# 从这里开始
cd /home/pt/bbb/examples/gc_tuning
go run gc_tuning_guide.go
```
