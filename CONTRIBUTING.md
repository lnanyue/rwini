# 贡献指南

感谢您对 readini 项目的兴趣！本文档提供了如何贡献代码的指导。

## 代码结构

```
rwini/
├── ini.go                    # 核心库代码（公开 API）
├── cmd.go                    # CLI 命令行实现
├── ini_test.go              # 单元测试
├── integration_test.go       # 集成测试
├── readini_test.go          # 原始兼容性测试
├── readini_bom_defaults_test.go  # BOM 和默认值测试
├── go.mod                   # Go 模块定义
├── README.md                # 项目文档
├── CONTRIBUTING.md          # 本文档
└── LICENSE                  # 开源许可证
```

## 开发环境

### 要求
- Go 1.21 或更高版本
- Git

### 设置

```bash
# 克隆仓库
git clone <repository>
cd rwini

# 运行测试
go test -v

# 运行基准测试
go test -bench=. -benchmem
```

## 代码风格

我们遵循 Go 的标准代码风格：

1. **命名规范**
   - 公开函数和类型：PascalCase
   - 私有函数：camelCase
   - 常量：UPPER_CASE
   - 包名：小写单词

2. **文档注释**
   - 所有公开符号必须有文档注释
   - 文档应以符号名开头
   - 使用完整句子

   ```go
   // ParseIni parses an INI file from reader with performance optimizations.
   func ParseIni(r io.Reader) (*Ini, error) {
       // ...
   }
   ```

3. **错误处理**
   - 检查并处理所有错误
   - 使用 `fmt.Errorf` 添加上下文
   - 使用 `%w` 进行错误包装

4. **测试**
   - 所有新功能必须有测试
   - 单元测试应在 `*_test.go` 文件中
   - 基准测试使用 `Benchmark` 前缀
   - 100% 代码覆盖率目标

## 提交流程

### 1. 创建分支

```bash
git checkout -b feature/your-feature-name
# 或
git checkout -b fix/bug-description
```

### 2. 编码和测试

```bash
# 确保代码通过所有测试
go test -v

# 检查代码覆盖率
go test -cover

# 使用 go fmt 格式化代码
go fmt ./...

# 检查代码质量（可选）
go vet ./...
```

### 3. 提交

```bash
git commit -m "Type: Brief description

Detailed explanation of changes.
- Point 1
- Point 2"
```

提交消息格式：
- **feat**: 新功能
- **fix**: bug 修复
- **docs**: 文档更新
- **test**: 测试相关
- **refactor**: 代码重构
- **perf**: 性能优化
- **chore**: 杂项（依赖更新等）

### 4. 推送和 PR

```bash
git push origin feature/your-feature-name
```

## 测试指南

### 单元测试

单元测试应该测试单个函数或方法的行为：

```go
func TestFunctionName(t *testing.T) {
    // 设置
    ini := NewIni()
    
    // 执行
    err := ini.Set("Section", "key", "value")
    
    // 验证
    if err != nil {
        t.Fatalf("Unexpected error: %v", err)
    }
    
    val, ok := ini.Get("Section", "key")
    if !ok || val != "value" {
        t.Fatalf("Expected 'value', got '%s'", val)
    }
}
```

### 集成测试

集成测试应该测试多个组件的交互：

```go
func TestEndToEnd(t *testing.T) {
    // 创建临时文件
    tmpFile := createTempIni(t)
    defer os.Remove(tmpFile)
    
    // 执行完整工作流
    // ...
    
    // 验证结果
}
```

### 基准测试

```bash
# 运行特定基准测试
go test -bench=BenchmarkParseIni -benchmem

# 比较性能变化
go test -bench=. -benchmem > new.txt
# 修改代码
go test -bench=. -benchmem > old.txt
# benchstat old.txt new.txt
```

## 提交检查清单

在提交 PR 之前，请确保：

- [ ] 代码遵循 Go 风格指南
- [ ] 所有函数都有文档注释
- [ ] 添加了必要的测试
- [ ] 所有测试都通过
- [ ] 代码覆盖率没有下降
- [ ] 没有引入 race conditions
- [ ] 没有未使用的导入或变量
- [ ] 使用 `go fmt` 格式化了代码
- [ ] 提交消息清晰准确

## 测试覆盖率

当前项目的测试覆盖率目标：

| 组件 | 目标 | 当前状态 |
|------|------|---------|
| ParseIni | 95%+ | ✅ |
| Write | 95%+ | ✅ |
| Get/Set | 100% | ✅ |
| Validation | 100% | ✅ |
| CLI 函数 | 80%+ | ✅ |

## 文档更新

当添加新功能时：

1. 在 `README.md` 中添加说明
2. 在代码中添加文档注释
3. 如需要，在相关章节中添加示例
4. 更新 CHANGELOG（如果有）

## 性能考虑

在提交优化代码时：

1. 提供基准测试结果
2. 解释性能提升的原因
3. 确保不牺牲可读性
4. 验证在各种场景下的性能

## 安全性

- 永远不要信任用户输入
- 对所有外部输入进行验证
- 检查 buffer overflows 和 race conditions
- 定期运行 `go test -race`

## 问题报告

报告 bug 时，请包括：

1. Go 版本
2. 操作系统
3. 问题的最小可重现示例
4. 预期行为和实际行为
5. 错误消息或日志输出

## 功能请求

提交功能请求时，请：

1. 清楚地描述所需功能
2. 解释为什么需要此功能
3. 提供可能的实现方法
4. 考虑向后兼容性

## 代码审查

所有代码都会经过审查。审查员可能会：

- 请求澄清或改进
- 建议不同的方法
- 指出性能问题
- 验证测试充分性

请认真对待反馈，并积极参与讨论。

## 许可证

通过贡献代码，您同意您的代码将在 MIT 许可证下发布。

## 联系方式

如有问题，请：
- 提交 Issue
- 查看现有讨论
- 阅读文档

感谢您的贡献！
