# ✅ 问题已解决

## 🔴 原始错误

```
Build Error: go build -o /home/pt/bbb/__debug_bin3813059383 -gcflags all=-N -l .
# bbb
./performance_optimization.go:233:6: main redeclared in this block
	./gc_tuning_guide.go:260:6: other declaration of main
./profiling_demo.go:80:6: main redeclared in this block
	./gc_tuning_guide.go:260:6: other declaration of main
./test.go:5:6: main redeclared in this block
	./gc_tuning_guide.go:260:6: other declaration of main (exit status 1)
```

---

## 🔍 问题原因

**多个 `main` 函数冲突**

在同一个 Go 包（package）中，不能有多个 `main` 函数。你的项目根目录有以下文件都定义了 `main`：

1. `test.go` - main 函数
2. `profiling_demo.go` - main 函数  
3. `performance_optimization.go` - main 函数
4. `gc_tuning_guide.go` - main 函数

当你运行 `go build .` 时，Go 编译器会尝试编译所有 `.go` 文件，导致冲突。

---

## ✅ 解决方案

### 方案：使用子目录组织代码

将每个示例放到独立的子目录中，每个子目录都是独立的 Go 模块。

#### 重组后的结构

```
/home/pt/bbb/
├── test.go                           # ✅ 唯一的根目录 main
├── go.mod
├── examples/                         # 📂 示例代码目录
│   ├── profiling/                    # ✅ 独立模块
│   │   ├── profiling_demo.go
│   │   └── go.mod
│   ├── performance/                  # ✅ 独立模块
│   │   ├── performance_optimization.go
│   │   ├── performance_benchmark_test.go
│   │   └── go.mod
│   └── gc_tuning/                    # ✅ 独立模块
│       ├── gc_tuning_guide.go
│       └── go.mod
└── *.md                              # 📖 文档
```

---

## 🚀 现在如何运行

### ✅ 正确的方式

#### 1. 运行根目录的 Hello World

```bash
cd /home/pt/bbb
go run test.go
```

#### 2. 运行 pprof 示例

```bash
cd /home/pt/bbb/examples/profiling
go run profiling_demo.go
```

#### 3. 运行性能优化示例

```bash
cd /home/pt/bbb/examples/performance
go run performance_optimization.go

# 运行基准测试
go test -bench=. -benchmem
```

#### 4. 运行 GC 调优示例

```bash
cd /home/pt/bbb/examples/gc_tuning
go run gc_tuning_guide.go
```

---

### ❌ 错误的方式

```bash
# 不要在根目录这样做
cd /home/pt/bbb
go build .          # ❌ 错误：多个 main 函数
go run .            # ❌ 错误：多个 main 函数

# 不要跨目录混合编译
go build ./...      # ❌ 错误
```

---

## 📋 执行的修复步骤

1. **创建子目录结构**
   ```bash
   mkdir -p examples/{profiling,performance,gc_tuning}
   ```

2. **移动示例文件**
   ```bash
   mv profiling_demo.go examples/profiling/
   mv performance_optimization.go examples/performance/
   mv gc_tuning_guide.go examples/gc_tuning/
   mv performance_benchmark_test.go examples/performance/
   ```

3. **初始化各子模块**
   ```bash
   cd examples/profiling && go mod init profiling
   cd ../performance && go mod init performance
   cd ../gc_tuning && go mod init gc_tuning
   ```

4. **修正 go.mod 版本格式**
   ```bash
   # 将所有 go 1.26.2 改为 go 1.26
   ```

5. **修复代码警告**
   ```bash
   # 修复 fmt.Println 的多余换行符
   ```

6. **创建文档**
   - `examples/README.md` - 示例使用说明
   - `QUICKSTART.md` - 快速开始指南
   - `FIXED.md` - 本文件

---

## ✅ 验证结果

所有示例现在都能正常运行：

```bash
# 测试根目录
$ go run test.go
Hello, World!

# 测试 profiling 示例
$ cd examples/profiling && go run profiling_demo.go
=== Go Performance Profiling Demo ===
Running CPU intensive task...
CPU task result: 4999999950000000
Profile files generated: cpu.prof, mem.prof

# 测试 performance 示例
$ cd examples/performance && go run performance_optimization.go
=== Go Performance Optimization Demo ===
Alloc = 0 MB
TotalAlloc = 0 MB
...

# 测试基准测试
$ cd examples/performance && go test -bench=BenchmarkSlice -benchmem
BenchmarkSliceWithoutPrealloc-16    12433    95562 ns/op    357629 B/op    19 allocs/op
BenchmarkSliceWithPrealloc-16       51814    22227 ns/op     81920 B/op     1 allocs/op
PASS

# 测试 gc_tuning 示例
$ cd examples/gc_tuning && go run gc_tuning_guide.go
========================================
   Go GC 调优完整指南
========================================
...
```

---

## 🎓 学到的知识

### Go 模块组织原则

1. **一个包只能有一个 main 函数**
   - 如果需要多个可执行程序，放在不同的包中

2. **使用子目录组织相关代码**
   - 每个子目录可以是独立的模块
   - 便于管理和维护

3. **每个模块有自己的 go.mod**
   - 独立的依赖管理
   - 独立的版本控制

### 最佳实践

✅ **推荐：**
```
project/
├── main.go              # 主程序
├── go.mod
├── cmd/                 # 命令行工具
│   ├── tool1/
│   └── tool2/
├── examples/            # 示例代码
│   ├── example1/
│   └── example2/
└── pkg/                 # 库代码
```

❌ **不推荐：**
```
project/
├── main1.go             # ❌ 多个 main
├── main2.go             # ❌ 多个 main
├── main3.go             # ❌ 多个 main
└── go.mod
```

---

## 📚 相关文档

- [快速开始指南](QUICKSTART.md) - 如何运行各个示例
- [示例说明](examples/README.md) - 详细的示例文档
- [学习指南](README_LEARNING.md) - 完整的学习路径

---

## 💡 提示

如果你想在根目录编译所有示例，可以：

### 选项1：分别编译

```bash
cd examples/profiling && go build .
cd ../performance && go build .
cd ../gc_tuning && go build .
```

### 选项2：使用 Makefile

创建 `Makefile`：

```makefile
.PHONY: build-all clean

build-all:
	cd examples/profiling && go build .
	cd examples/performance && go build .
	cd examples/gc_tuning && go build .

clean:
	rm -f examples/*/cpu.prof examples/*/mem.prof
	find examples -name "__debug_*" -delete
```

然后运行：
```bash
make build-all
```

---

## 🎉 总结

**问题：** 多个 `main` 函数导致编译冲突

**解决：** 使用子目录组织代码，每个示例独立成模块

**结果：** ✅ 所有示例都能正常运行，结构更清晰

**收益：**
- ✅ 解决了编译错误
- ✅ 代码组织更合理
- ✅ 便于学习和维护
- ✅ 符合 Go 最佳实践

---

**问题已完全解决！现在可以愉快地学习 Go 性能优化了！** 🚀
