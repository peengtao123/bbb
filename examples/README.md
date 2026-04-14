# Go 性能优化示例代码

这个目录包含了独立的性能优化示例，每个子目录都是一个完整的Go模块。

## 📁 目录结构

```
examples/
├── profiling/          # pprof 性能分析示例
│   ├── profiling_demo.go
│   └── go.mod
├── performance/        # 性能优化技巧示例
│   ├── performance_optimization.go
│   ├── performance_benchmark_test.go
│   └── go.mod
└── gc_tuning/          # GC 调优示例
    ├── gc_tuning_guide.go
    └── go.mod
```

## 🚀 运行示例

### 1. pprof 性能分析

```bash
cd examples/profiling

# 生成 profile 文件
go run profiling_demo.go

# 或者使用 HTTP 模式（修改代码中的 mode = "http"）
go run profiling_demo.go

# 分析生成的 profile
go tool pprof cpu.prof
go tool pprof mem.prof
```

### 2. 性能优化技巧

```bash
cd examples/performance

# 运行优化示例
go run performance_optimization.go

# 运行基准测试
go test -bench=. -benchmem

# 详细输出
go test -bench=. -benchmem -v
```

### 3. GC 调优指南

```bash
cd examples/gc_tuning

# 运行 GC 调优示例
go run gc_tuning_guide.go
```

## 📖 学习建议

1. **按顺序学习**
   - 先运行 `gc_tuning` 了解基础概念
   - 再运行 `performance` 学习优化技巧
   - 最后使用 `profiling` 分析实际性能

2. **阅读源码**
   - 每个示例都有详细的注释
   - 理解每个优化技巧的原理

3. **动手实践**
   - 修改参数观察效果
   - 应用到你的项目中

4. **运行基准测试**
   ```bash
   cd examples/performance
   go test -bench=. -benchmem
   ```

## ⚠️ 注意事项

- **不要**在根目录运行 `go build .` 或 `go run .`
- 每个示例都是**独立的模块**
- 需要进入对应的子目录运行

## 🔧 常见问题

### Q: 为什么不能直接在根目录编译？

A: 因为根目录的 `test.go` 和各个示例文件都有 `main` 函数，会导致冲突。每个示例应该单独运行。

### Q: 如何查看所有可用的示例？

A: 查看本目录结构，每个子目录都是一个独立的示例。

### Q: 可以合并这些示例吗？

A: 不建议。保持独立性更有利于学习和复用。如果需要整合，可以将它们改名为不同的包。

## 📚 相关文档

- [完整优化指南](../PERFORMANCE_OPTIMIZATION_GUIDE.md)
- [速查卡片](../CHEATSHEET.md)
- [测试结果](../PERFORMANCE_SUMMARY.md)

---

**Happy Learning!** 🎉
