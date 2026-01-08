# wlog

> 一个高性能、易用、可扩展的 Go 语言日志库

## 项目状态

🚧 **开发中** - 当前版本: v1.0.0-alpha

## 特性

- ✅ **多级别日志** - 支持 Trace、Debug、Info、Warn、Error、Fatal 六种级别
- ✅ **结构化日志** - 支持 WithField/WithFields 添加自定义字段
- ✅ **多种格式** - 支持纯文本、JSON 格式输出
- ✅ **多输出目标** - 支持控制台、文件、io.Writer 接口
- ✅ **链式调用** - 流畅的 API 设计
- 🚧 **日志轮转** (v1.1.0)
- 🚧 **异步写入** (v1.2.0)
- 🚧 **钩子机制** (v1.3.0)

## 快速开始

### 安装

```bash
go get github.com/yingzai/wlog
```

### 基础使用

```go
package main

import "github.com/yingzai/wlog"

func main() {
    // 创建默认 logger
    logger := wlog.New()

    // 基础日志
    logger.Info("Hello, World!")

    // 带字段的结构化日志
    logger.WithField("user_id", 12345).Info("User logged in")

    // 多个字段
    logger.WithFields(wlog.Fields{
        "user_id": 12345,
        "action":  "login",
        "ip":      "192.168.1.1",
    }).Info("User logged in")
}
```

### 配置 Logger

```go
import (
    "github.com/yingzai/wlog"
    "github.com/yingzai/wlog/level"
    "github.com/yingzai/wlog/formatter"
    "github.com/yingzai/wlog/output"
)

// 创建自定义配置的 logger
logger := wlog.New(
    wlog.WithLevel(level.DebugLevel),
    wlog.WithFormatter(formatter.JSONFormatter{}),
    wlog.WithOutput(output.FileOutput("app.log")),
)
```

## 日志级别

```go
logger.Trace("追踪信息")
logger.Debug("调试信息")
logger.Info("一般信息")
logger.Warn("警告信息")
logger.Error("错误信息")
logger.Fatal("致命信息") // 会调用 os.Exit(1)
```

## 结构化日志

```go
// 单个字段
logger.WithField("user_id", 123).Info("User action")

// 多个字段
logger.WithFields(wlog.Fields{
    "event": "user_login",
    "user_id": 123,
    "ip": "127.0.0.1",
}).Info("User logged in")

// 链式调用
logger.WithField("module", "auth").
       WithField("user_id", 123).
       Info("Authentication successful")
```

## 格式化选项

### 文本格式

```go
logger := wlog.New(
    wlog.WithFormatter(formatter.TextFormatter{
        TimestampFormat: "2006-01-02 15:04:05",
        FullTimestamp:   true,
    }),
)
```

### JSON 格式

```go
logger := wlog.New(
    wlog.WithFormatter(formatter.JSONFormatter{}),
)
```

### 带颜色的控制台输出

```go
logger := wlog.New(
    wlog.WithFormatter(formatter.ConsoleFormatter{}),
)
```

## 输出目标

### 控制台输出

```go
// 默认输出到 stdout
logger := wlog.New()

// 输出到 stderr
logger := wlog.New(
    wlog.WithOutput(output.StderrOutput()),
)
```

### 文件输出

```go
logger := wlog.New(
    wlog.WithOutput(output.FileOutput("app.log")),
)
```

### 多输出

```go
logger := wlog.New(
    wlog.WithOutput(output.MultiOutput(
        output.StdoutOutput(),
        output.FileOutput("app.log"),
    )),
)
```

## 性能

wlog 设计注重性能：

- 零外部依赖
- 高效的内存管理
- 并发安全

基准测试 (待补充):

```
BenchmarkInfo-8    1000000    1000 ns/op
```

## 路线图

查看 [ROADMAP.md](ROADMAP.md) 了解详细的版本规划。

- ✅ v1.0.0 - MVP (开发中)
- 🚧 v1.1.0 - 文件与轮转
- 📋 v1.2.0 - 性能与异步
- 📋 v1.3.0 - 高级特性
- 📋 v2.0.0 - 架构升级

## 项目结构

```
wlog/
├── logger.go          # Logger 接口定义
├── default.go         # 默认实现
├── config.go          # 配置结构
├── options.go         # 选项模式
├── level/             # 日志级别
├── formatter/         # 格式化器
├── output/            # 输出目标
└── examples/          # 示例代码
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 作者

yingzai
