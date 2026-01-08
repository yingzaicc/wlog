# wlog 需求文档

## 3.1 项目概述

**项目名称**: wlog
**项目描述**: 一个高性能、易用、可扩展的 Go 语言日志库
**目标用户**: Go 应用开发者

## 3.2 功能需求

### FR1: 日志级别管理
- [ ] 支持 6 种日志级别：Trace、Debug、Info、Warn、Error、Fatal
- [ ] 可动态调整日志级别
- [ ] Fatal 级别日志输出后程序应退出
- [ ] 支持级别字符串与枚举值相互转换

### FR2: 日志格式化
- [ ] 支持纯文本格式输出
- [ ] 支持结构化 JSON 格式输出
- [ ] 终端输出支持颜色区分不同级别
- [ ] 自定义格式模板
- [ ] 自动添加时间戳、文件名、行号等信息

### FR3: 多输出目标
- [ ] 支持输出到标准输出（stdout）
- [ ] 支持输出到标准错误（stderr）
- [ ] 支持输出到文件
- [ ] 支持同时输出到多个目标
- [ ] 支持 io.Writer 接口适配

### FR4: 日志轮转
- [ ] 按文件大小自动轮转
- [ ] 按时间自动轮转（每天、每小时）
- [ ] 限制日志文件数量
- [ ] 支持压缩旧日志文件
- [ ] 可配置保留天数

### FR5: 结构化日志
- [ ] 支持添加自定义字段（WithField/WithFields）
- [ ] 支持链式调用
- [ ] 支持格式化消息（Printf 风格）

### FR6: 上下文追踪
- [ ] 支持添加 RequestID/TraceID
- [ ] 支持跨 goroutine 传递上下文

### FR7: 日志过滤
- [ ] 支持全局日志级别过滤
- [ ] 支持按包/路径设置不同级别
- [ ] 支持自定义过滤规则

### FR8: 异步写入
- [ ] 可选的异步写入模式
- [ ] 配置缓冲区大小
- [ ] 优雅关闭，确保日志全部写入

### FR9: 钩子机制
- [ ] 提供钩子接口
- [ ] 支持日志级别钩子
- [ ] 支持日志前后处理钩子

### FR10: 性能优化
- [ ] 使用对象池减少内存分配
- [ ] 零分配日志记录（可选）
- [ ] 并发安全
- [ ] 高性能场景下不阻塞业务逻辑

## 3.3 非功能需求

### NFR1: 性能
- 同步写入模式下，单次日志调用耗时 < 100μs
- 异步写入模式下，单次日志调用耗时 < 10μs
- 支持 10k+ QPS 的日志吞吐量

### NFR2: 可靠性
- 日志写入失败应有明确的错误处理
- 进程异常退出时，缓冲区日志不应丢失
- 文件写入支持原子操作

### NFR3: 易用性
- API 设计简洁直观
- 提供丰富的使用示例
- 支持一行代码初始化默认 Logger
- 完善的文档和注释

### NFR4: 可扩展性
- 核心接口清晰，易于实现自定义扩展
- 支持自定义格式化器
- 支持自定义输出目标
- 支持自定义钩子

### NFR5: 兼容性
- 支持 Go 1.18+
- 兼容标准库 log 接口
- 支持主流 Go 框架集成

## 3.4 使用场景

### 场景 1: 基础日志记录
```go
logger := wlog.New()
logger.Info("Application started")
```

### 场景 2: 结构化日志
```go
logger.WithFields(wlog.Fields{
    "user_id": 12345,
    "action": "login",
}).Info("User logged in")
```

### 场景 3: 文件输出与轮转
```go
logger := wlog.New(
    wlog.WithOutput(&wlog.FileOutput{
        Filename: "app.log",
        MaxSize:  100,    // 100MB
        MaxAge:    7,     // 7 days
    }),
)
```

### 场景 4: 异步日志
```go
logger := wlog.New(
    wlog.WithAsync(1000), // buffer size
)
```

## 3.5 API 设计示例

```go
// 基础接口
type Logger interface {
    Debug(msg string)
    Info(msg string)
    Warn(msg string)
    Error(msg string)
    Fatal(msg string)

    WithFields(fields Fields) Logger
    WithField(key string, value interface{}) Logger
}

// 配置选项
type Option func(*Config)

func WithLevel(level Level) Option
func WithOutput(output Output) Option
func WithFormatter(formatter Formatter) Option
func WithAsync(bufferSize int) Option
```

## 3.6 依赖管理

**最小依赖原则**:
- 核心功能零外部依赖
- 可选功能（如压缩）使用标准库
- 避免引入重型依赖

## 3.7 测试策略

- 单元测试覆盖率 > 80%
- 基准测试监控性能
- 集成测试验证端到端功能
- 并发测试确保线程安全
