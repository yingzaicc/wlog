# wlog 开发路线图

## 版本规划

---

## 📦 v1.0.0 - MVP (最小可用产品)

**目标**: 提供可用的核心日志功能，满足基本使用场景

### 核心功能
- ✅ **FR1**: 日志级别管理
  - 支持 6 种级别：Trace、Debug、Info、Warn、Error、Fatal
  - 可动态调整级别
  - Fatal 自动退出

- ✅ **FR2**: 基础日志格式化
  - 纯文本格式
  - JSON 格式
  - 终端颜色输出

- ✅ **FR3**: 基础输出
  - stdout/stderr 输出
  - 文件输出（单个文件）
  - io.Writer 接口适配

- ✅ **FR5**: 结构化日志（基础）
  - WithField/WithFields
  - 链式调用

### API 设计
```go
logger := wlog.New()
logger.Info("Hello, World!")
logger.WithField("user_id", 123).Info("User logged in")
```

### 使用场景
- ✅ 场景 1: 基础日志记录
- ✅ 场景 2: 结构化日志

---

## 📦 v1.1.0 - 文件与轮转

**目标**: 完善文件输出和日志管理功能

### 新增功能
- ✅ **FR4**: 日志轮转
  - 按文件大小轮转
  - 按时间轮转（按天）
  - 限制文件数量
  - 旧日志压缩（gzip）

- ✅ **FR3**: 多输出目标
  - 同时输出到控制台和文件
  - 按级别分文件输出

- ✅ **FR2**: 增强格式化
  - 自定义格式模板
  - 可配置的字段显示

### API 设计
```go
logger := wlog.New(
    wlog.WithOutput(&wlog.RotateFileOutput{
        Filename:  "app.log",
        MaxSize:   100,  // 100MB
        MaxAge:     7,   // 7 days
        MaxBackups: 10,
        Compress:   true,
    }),
)
```

### 使用场景
- ✅ 场景 3: 文件输出与轮转

---

## 📦 v1.2.0 - 性能与异步

**目标**: 优化性能，支持高并发场景

### 新增功能
- ✅ **FR8**: 异步写入
  - 可选异步模式
  - 可配置缓冲区大小
  - 优雅关闭

- ✅ **FR10**: 性能优化
  - buffer 对象池
  - 减少内存分配
  - 并发安全优化

- ✅ **FR6**: 上下文追踪
  - 支持 RequestID
  - 支持 TraceID

### API 设计
```go
logger := wlog.New(
    wlog.WithAsync(1000), // 异步，buffer size = 1000
)

defer logger.Close() // 优雅关闭

logger.WithField("request_id", uuid.New().String()).Info("Handling request")
```

### 性能目标
- 同步模式: < 100μs
- 异步模式: < 10μs
- 支持 10k+ QPS

---

## 📦 v1.3.0 - 高级特性

**目标**: 提供灵活的扩展和定制能力

### 新增功能
- ✅ **FR9**: 钩子机制
  - 日志级别钩子
  - 前后处理钩子
  - 内置常用钩子

- ✅ **FR7**: 日志过滤
  - 全局级别过滤
  - 按包/路径过滤
  - 自定义过滤器

- ✅ **FR5**: 结构化日志（增强）
  - Printf 风格格式化
  - 支持任意类型

- ✅ **FR2**: 更多格式化器
  - 自定义格式化器接口
  - 更多输出格式支持

### API 设计
```go
// 钩子示例
logger.AddHook(&AlertHook{
    Level: wlog.ErrorLevel,
    Callback: func(entry *wlog.Entry) {
        sendAlert(entry.Message)
    },
})

// 过滤示例
logger := wlog.New(
    wlog.WithFilter(&wlog.LevelFilter{
        "mypackage": wlog.DebugLevel,
        "default":   wlog.InfoLevel,
    }),
)
```

### 使用场景
- ✅ 场景 4: 异步日志
- ✅ 钩子和自定义扩展

---

## 📦 v2.0.0 - 架构升级

**目标**: 重大架构优化，零分配设计

### 重大更新
- ✅ **零分配优化**
  - 零分配 API 设计
  - 字节复用技术
  - 编译期优化

- ✅ **API 重构**
  - 更简洁的 API
  - 更好的类型安全
  - 保持向后兼容

- ✅ **更多输出适配器**
  - syslog 支持
  - 网络输出（TCP/UDP）
  - Elasticsearch/Kafka 集成
  - Fluentd 集成

- ✅ **可观测性增强**
  - OpenTelemetry 集成
  - Metrics 支持
  - 采样日志

### API 设计
```go
// 零分配 API
logger := wlog.New()
logger.InfoStr("Hello, World!") // 不产生任何堆分配

// 网络输出
logger := wlog.New(
    wlog.WithOutput(&wlog.NetworkOutput{
        Protocol: "tcp",
        Address:  "log-server:514",
    }),
)
```

---

## 📊 版本优先级总结

| 版本 | 优先级 | 开发周期 | 核心价值 |
|------|--------|----------|----------|
| **v1.0.0** | ⭐⭐⭐⭐⭐ | 1-2 周 | MVP，快速可用 |
| **v1.1.0** | ⭐⭐⭐⭐ | 1 周 | 生产环境必需 |
| **v1.2.0** | ⭐⭐⭐⭐ | 1-2 周 | 高性能场景必需 |
| **v1.3.0** | ⭐⭐⭐ | 1 周 | 高级定制需求 |
| **v2.0.0** | ⭐⭐ | 2-3 周 | 长期架构优化 |

---

## 🎯 推荐实施路线

**阶段 1: 快速验证** (v1.0.0)
- 实现核心日志功能
- 发布 MVP 版本
- 收集用户反馈

**阶段 2: 生产就绪** (v1.1.0 + v1.2.0)
- 完善文件管理
- 优化性能
- 可用于生产环境

**阶段 3: 功能增强** (v1.3.0)
- 扩展性和定制
- 满足高级需求

**阶段 4: 长期演进** (v2.0.0)
- 架构优化
- 零分配设计
- 生态系统集成

---

## 开发记录

### v1.0.0 开发进度 ✅ 已完成

- [x] 项目初始化
- [x] 日志级别实现 (level包)
- [x] 核心接口设计 (logger.go)
- [x] 格式化器实现 (formatter包)
  - [x] TextFormatter - 纯文本格式
  - [x] JSONFormatter - JSON格式
  - [x] ConsoleFormatter - 控制台彩色格式
- [x] 输出实现 (output包)
  - [x] StdoutOutput - 标准输出
  - [x] StderrOutput - 标准错误
  - [x] FileOutput - 文件输出
  - [x] MultiOutput - 多输出
  - [x] WriterOutput - io.Writer适配器
- [x] 默认 Logger 实现 (default.go)
- [x] 配置和选项模式 (config.go, options.go)
- [x] 示例代码
  - [x] 基础示例 (examples/basic)
  - [x] 高级示例 (examples/advanced)
- [x] 单元测试
  - [x] level包测试
  - [x] formatter包测试
  - [x] default包测试
- [x] 文档
  - [x] README.md
  - [x] REQUIREMENTS.md
  - [x] ROADMAP.md
- [x] Makefile

**发布状态**: v1.0.0 核心功能已完成 ✅

### v1.1.0 开发进度 (计划中)

- [ ] 文件轮转实现
- [ ] 时间轮转
- [ ] 文件压缩
- [ ] 多输出增强
