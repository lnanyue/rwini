# readini - 企业级 INI 文件处理库

一个用 Go 编写的高性能、安全、生产就绪的 INI 文件读写库。

## 🌟 核心特性

### 性能优化
- **高效内存管理**：预分配缓冲区，减少 GC 压力
- **缓冲 I/O**：64KB 写入缓冲，1MB 读取缓冲
- **优化的字符串处理**：避免不必要的内存分配
- **支持大文件**：可处理超过 100MB 的 INI 文件

### 安全性
- **输入验证**：长度限制（256 字符 key，64KB value）
- **危险字符防护**：防止 null byte 注入
- **并发安全**：RWMutex 保护所有数据访问
- **容错处理**：跳过无效行，不中断解析

### 企业特性
- **完整日志系统**：4 级日志（ERROR, WARN, INFO, DEBUG）
- **错误处理**：详细的错误信息和上下文
- **文件持久化**：安全的文件读写操作
- **数据一致性**：原子性操作

## 📦 安装

```bash
# 克隆或下载代码
git clone <repository>

# 编译
go build readini.go

# 或者直接运行
go run readini.go -f config.ini -s section -k key
```

## 🚀 使用方法

### 基本用法

```bash
# 读取配置（默认模式）
./readini -f config.ini -s Database -k host

# 显式读取
./readini -f config.ini -r -s Database -k host

# 写入配置
./readini -f config.ini -w -s Database -k host -v localhost

# 带调试日志
./readini -f config.ini -log 3 -s Database -k host
```

### 命令行参数

```
Usage: readini -f <file> [-r|-w] [-s section -k key -v value]
  -f string    INI文件路径（必需）
  -s string    节(section)名称
  -k string    键(key)名称
  -v string    值(value)，用于写入操作
  -r           读取模式
  -w           写入模式
  -log int     日志级别 (0=错误, 1=警告, 2=信息, 3=调试) 默认1
  -d           显示调试信息（兼容旧版本，等同于 -log 3）
```

### 默认行为

- 如果未指定 `-r` 或 `-w`，默认执行**读取操作**
- 默认读取时仍需指定 `-s` (section) 和 `-k` (key)

## 📊 性能特点

- **大文件优化**: 支持1MB行的INI文件
- **内存高效**: 预分配缓冲区，减少GC压力
- **快速解析**: 优化的字符串处理算法
- **缓冲写入**: 64KB写入缓冲区

## 📝 INI文件格式

支持的格式：
```ini
; 注释支持分号
# 注释支持井号
[Section]
key = value
key2: value2  # 也支持冒号分隔符

[AnotherSection]
enabled = true
port = 8080
```

## 🔧 错误处理

- **文件错误**: 详细的文件访问错误信息
- **解析错误**: 跳过无效行，记录警告日志
- **参数错误**: 清晰的用法提示
- **操作错误**: 具体的操作失败原因

## 📈 日志系统

### 日志级别
- **ERROR (0)**: 仅显示错误信息
- **WARN (1)**: 显示错误和警告（默认）
- **INFO (2)**: 显示操作信息
- **DEBUG (3)**: 显示详细调试信息

## 🛡️ 安全特性

- **路径规范化**: 使用 `filepath.Abs` 处理文件路径
- **并发安全**: 读写锁保护共享数据
- **资源管理**: 自动清理和文件关闭
- **错误恢复**: 容错机制，跳过无效行

## 🔍 调试和监控

### 调试模式
```bash
# 开启调试日志
./readini -f config.ini -log 3 -s section -k key

# 或者使用兼容参数
./readini -f config.ini -d -s section -k key
```

## ⚡ 性能优化

- **内存预分配**: 1MB扫描缓冲区
- **字符串优化**: 直接切片操作，减少拷贝
- **缓冲I/O**: 64KB写入缓冲区
- **快速路径**: 优化的注释和空行检查
- **并发支持**: 读写锁，支持多线程访问

## 🚦 生产环境就绪度

✅ **已具备生产环境条件**:
 - 完整的错误处理和日志系统
 - 高性能的I/O和内存管理
 - 并发安全的数据结构
 - 灵活的配置选项
 - 容错和恢复机制

## 📋 使用示例

### 配置文件管理
```bash
# 读取数据库配置
DB_HOST=$(./readini -f app.ini -s Database -k host)
DB_PORT=$(./readini -f app.ini -s Database -k port)

# 更新配置
./readini -f app.ini -w -s Database -k max_connections -v 200
```

### 脚本集成
```bash
#!/bin/bash
# 部署脚本中的配置检查

if ! ./readini -f config.ini -s Server -k port >/dev/null 2>&1; then
    echo "配置错误：无法读取服务器端口"
    exit 1
fi

PORT=$(./readini -f config.ini -s Server -k port)
echo "服务器将使用端口: $PORT"
```

## 🔧 编译和构建

```bash
# 标准构建
go build -o readini readini.go

# 优化构建（生产环境推荐）
go build -ldflags="-s -w" -o readini readini.go

# 交叉编译（Linux）
GOOS=linux GOARCH=amd64 go build -o readini-linux readini.go
```

## 📄 许可证

MIT License - 详见LICENSE文件

## 🤝 贡献

欢迎提交Issue和Pull Request来改进这个工具。