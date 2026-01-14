# 项目架构文档

## 概述

readini 是一个分为两层的 Go 项目：

1. **库层**（Library）- `ini.go`
2. **CLI 层**（Command Line Interface）- `cmd.go`

这种分离设计使得库可以被其他 Go 项目导入使用，同时提供了一个独立的命令行工具。

## 架构图

```
┌─────────────────────────────────────────┐
│           应用程序调用                   │
├─────────────────────────────────────────┤
│                CLI (cmd.go)              │
│  ┌─────────────────────────────────┐   │
│  │ main()                           │   │
│  │ ├─ parseAndValidateFlags()       │   │
│  │ ├─ setupFileProcessing()         │   │
│  │ ├─ performReadOperation()        │   │
│  │ ├─ performWriteOperation()       │   │
│  │ └─ showDebugInfo()               │   │
│  └─────────────────────────────────┘   │
├─────────────────────────────────────────┤
│              核心库 (ini.go)            │
│  ┌─────────────────────────────────┐   │
│  │ 数据结构                         │   │
│  │ ├─ Ini {Sections, mu}          │   │
│  │ └─ 常量（MaxKeyLength 等）     │   │
│  ├─────────────────────────────────┤   │
│  │ 核心函数                         │   │
│  │ ├─ NewIni()                      │   │
│  │ ├─ ParseIni()                    │   │
│  │ ├─ Get()                         │   │
│  │ ├─ Set()                         │   │
│  │ ├─ Write()                       │   │
│  │ └─ GetAll()                      │   │
│  ├─────────────────────────────────┤   │
│  │ 日志系统                         │   │
│  │ ├─ InitLogger()                  │   │
│  │ ├─ LogMessage()                  │   │
│  │ └─ 日志级别常量                 │   │
│  ├─────────────────────────────────┤   │
│  │ 验证函数                         │   │
│  │ ├─ validateKey()                 │   │
│  │ └─ validateValue()               │   │
│  └─────────────────────────────────┘   │
├─────────────────────────────────────────┤
│              操作系统/IO                 │
│  (os, bufio, io)                        │
└─────────────────────────────────────────┘
```

## 核心组件详解

### 1. 数据结构层

#### Ini 结构体

```go
type Ini struct {
    Sections map[string]map[string]string
    mu       sync.RWMutex
}
```

**职责**：
- 存储解析的 INI 数据
- 保护并发访问

**设计决策**：
- 使用 `map[string]map[string]string` 实现嵌套结构
- 使用 `RWMutex` 允许多个并发读取
- Section 和 Key 不区分大小写（Go maps 区分大小写，但我们的查询应该标准化）

### 2. 核心功能

#### ParseIni(r io.Reader) (*Ini, error)

**流程**：
```
扫描文件行
    ↓
移除 BOM（如果存在）
    ↓
跳过空行和注释
    ↓
解析 Section 头
    ↓
解析 Key=Value 对
    ↓
验证输入
    ↓
存储到 Sections
```

**性能优化**：
- 预分配 1MB 缓冲区
- 快速路径检查第一字符
- 避免不必要的字符串拷贝

#### Set(section, key, value string) error

**流程**：
```
验证 Section 长度和内容
    ↓
验证 Key 长度和内容
    ↓
验证 Value 长度和内容
    ↓
加锁
    ↓
创建 Section（如果不存在）
    ↓
设置值
    ↓
解锁
```

**安全特性**：
- 输入验证
- 互斥锁保护
- 错误返回

#### Write(w io.Writer) error

**流程**：
```
获取读锁
    ↓
提取所有 Section 名
    ↓
按字母顺序排序
    ↓
为每个 Section：
    ├─ 写入 [Section] 头
    ├─ 提取所有 Key
    ├─ 按字母顺序排序
    └─ 写入每个 Key=Value
    ↓
刷新缓冲区
```

**性能优化**：
- 使用 64KB 缓冲区
- 批量写入操作
- 预分配容量

### 3. 日志系统

**分级设计**：
```
LogLevelError (0) ─────────┐
LogLevelWarn  (1) ────────┤──→ 输出到 stderr
LogLevelInfo  (2) ────────┤
LogLevelDebug (3) ────────┘
```

**全局变量**：
- `logger` - log.Logger 实例
- `logLevel` - 当前日志级别

**设计考虑**：
- 标准库的 log 包用于简单性
- 生产应用可考虑升级到 zap/logrus

### 4. 验证层

**validateKey()**：
- 检查非空
- 检查长度 ≤ 256
- 检查无 null byte

**validateValue()**：
- 检查长度 ≤ 64KB
- 检查无 null byte

**为什么验证**：
- 防止内存滥用
- 防止注入攻击
- 确保数据完整性

## CLI 层架构

### 主函数流程

```
解析命令行标志
    ↓
初始化日志
    ↓
获取文件句柄
    ↓
解析 INI 文件
    ↓
判断操作模式
    ├─ 读取模式 ────→ performReadOperation()
    ├─ 写入模式 ────→ performWriteOperation()
    └─ 默认模式 ────→ performDefaultReadOperation()
    ↓
关闭资源
```

### 操作处理

每个操作函数负责：
1. 验证参数
2. 执行操作
3. 错误处理
4. 用户反馈

## 并发设计

### 读写锁使用

```go
// 读操作 - 允许并发
ini.mu.RLock()
val, ok := ini.Sections[section][key]
ini.mu.RUnlock()

// 写操作 - 互斥
ini.mu.Lock()
ini.Sections[section][key] = value
ini.mu.Unlock()
```

### 线程安全保证

- ✅ 多个 goroutine 可以并发读取
- ✅ 单个 goroutine 进行写入时，其他读取被阻止
- ✅ 写入完成后，读取继续

## 内存管理

### 缓冲区策略

```
读取缓冲区: 1MB
    用途: Scanner 缓冲
    何时: ParseIni()
    
写入缓冲区: 64KB
    用途: BufferedWriter 缓冲
    何时: Write()
```

### GC 优化

- 预分配切片容量
- 重用 buffer
- 避免频繁的小分配

## 错误处理策略

### 分类

1. **致命错误** - 立即返回
   - 文件无法打开
   - 内存不足
   
2. **可恢复错误** - 记录并继续
   - 无效的 INI 行
   - 值超过长度限制
   
3. **警告** - 记录继续
   - 不常见的格式
   - 空值

### 错误信息包含

- 错误类型
- 行号（如适用）
- 上下文信息
- 建议的修复方法

## 测试架构

### 测试分类

```
ini_test.go (40+ 单元测试)
    ├─ 功能测试 (TestSet*, TestGet*, etc.)
    ├─ 错误处理测试 (TestSet*Invalid, etc.)
    ├─ 边界条件测试 (TestParse*Large, etc.)
    └─ 基准测试 (BenchmarkParse*, etc.)

integration_test.go (15+ 集成测试)
    ├─ 文件 I/O 测试
    ├─ 工作流测试
    ├─ 特殊字符测试
    └─ 端到端测试

readini_test.go 和 readini_bom_defaults_test.go
    └─ 原始功能验证
```

### 测试覆盖率目标

```
核心函数: 100%
├─ ParseIni
├─ Write
├─ Get/Set
└─ 验证函数

日志系统: 100%
错误处理: 95%+
CLI 函数: 80%+

总体: 85%+ 目标
```

## 性能考虑

### 时间复杂度

| 操作 | 复杂度 | 说明 |
|------|--------|------|
| Get | O(1) | 两次 map 查找 |
| Set | O(1) | map 插入 |
| ParseIni | O(n) | 线性扫描 |
| Write | O(m log m) | m = sections，需要排序 |

### 空间复杂度

| 操作 | 复杂度 | 说明 |
|------|--------|------|
| Ini | O(k) | k = 总键值对数 |
| ParseIni | O(n) | n = 文件大小 |

## 可扩展性

### 添加新功能

1. **新的解析格式**
   - 在 ParseIni 中添加格式检测
   - 创建新的解析函数
   - 添加测试

2. **新的输出格式**
   - 创建新的 Write 变体
   - 例如：WriteJSON(), WriteYAML()
   
3. **新的验证规则**
   - 扩展 validateKey() 或 validateValue()
   - 添加新的验证函数
   - 更新测试

## 依赖关系

### 标准库

- `bufio` - 缓冲 I/O
- `flag` - 命令行标志
- `fmt` - 格式化
- `io` - I/O 接口
- `log` - 日志记录
- `os` - 操作系统接口
- `path/filepath` - 路径处理
- `sort` - 排序
- `strings` - 字符串操作
- `sync` - 同步原语
- `time` - 时间（用于日志）

### 第三方库

无依赖 - 仅使用标准库

## 未来改进方向

1. **性能**
   - 实现自定义 Section 索引
   - 考虑使用 sync.Map
   
2. **功能**
   - 配置热加载
   - 多格式支持
   - 结构标记（struct tags）
   
3. **工具**
   - CLI 增强（batch 操作）
   - GUI 工具
   - 配置迁移工具
   
4. **测试**
   - Fuzzing 测试
   - 压力测试
   - Profiling

## 总结

readini 采用分层架构，清晰分离了库功能和 CLI 实现。通过以下设计获得了生产级别的质量：

- ✅ 完整的输入验证
- ✅ 线程安全的并发访问
- ✅ 优化的内存和 I/O 性能
- ✅ 全面的错误处理
- ✅ 广泛的测试覆盖
- ✅ 清晰的代码组织
