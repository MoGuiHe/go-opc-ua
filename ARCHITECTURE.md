# OPC UA 服务器 - 架构设计文档

## 目录

1. [整体架构](#整体架构)
2. [模块设计](#模块设计)
3. [数据流](#数据流)
4. [扩展性](#扩展性)
5. [安全考虑](#安全考虑)

## 整体架构

### 系统分层

```
┌─────────────────────────────────────────────────────┐
│                  应用层 (CLI)                        │
│              cmd/main.go - 程序入口                 │
└─────────────────┬───────────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────────┐
│              业务逻辑层 (Business Logic)             │
├──────────────┬──────────────┬──────────────┬────────┤
│ 数据采集器    │ 区块链处理器 │  算力中心    │ 日志系 │
│ (Collector)  │(Blockchain)  │ (ComputeC.)  │ 统      │
└──────┬────────┴──────┬───────┴───────┬──────┴───┬────┘
       │               │               │          │
┌──────▼──────────────▼───────────────▼──────────▼────┐
│           协议处理层 (Protocol Layer)               │
├──────────────────────┬──────────────────────────────┤
│  OPC UA协议栈        │  TCP数据处理                │
│  (opcua_server.go)   │  (data_handler.go)         │
└──────────┬───────────┴────────┬─────────────────────┘
           │                    │
┌──────────▼────────────────────▼─────────────────────┐
│           网络层 (Network Layer)                    │
├────────────────────┬─────────────────────────────────┤
│  OPC UA TCP/IP     │  TCP/IP Client                │
│  (端口4840)        │  (端口50001)                 │
└────────────┬───────┴──────────┬──────────────────────┘
             │                  │
└─────────────┴──────────────────┘
             ↕
     外部系统和客户端
```

### 分层说明

| 层级 | 组件 | 职责 |
|------|------|------|
| **应用层** | main.go | 程序入口、初始化、生命周期管理 |
| **业务逻辑层** | Collector, Blockchain, ComputeCenter, Logger | 核心业务功能实现 |
| **协议层** | OPCUAServer, DataHandler | 协议处理和数据转换 |
| **网络层** | TCP/IP Sockets | 网络通信 |

## 模块设计

### 1. OPC UA服务器模块

```
OPCUAServer
├── Configuration
│   ├── Endpoint
│   ├── ListenPort
│   └── ListenAddr
├── OPC UA Instance
│   ├── Namespace Management
│   ├── Node Management
│   │   ├── Root Object
│   │   ├── Devices Object
│   │   ├── Sensors Object
│   │   └── Status Object
│   └── Variable Updates
├── Connection Management
└── Lifecycle
    ├── Initialize()
    ├── Start()
    └── Stop()
```

**设计特点**:
- 单例模式管理OPC UA服务器实例
- 自动命名空间创建和节点管理
- 支持动态变量更新
- 线程安全的节点访问

### 2. 数据处理模块

```
DataHandler
├── TCP Server
│   ├── Listener (端口50001)
│   ├── Connection Pool
│   └── Read/Write Handlers
├── Data Parsing
│   ├── JSON Unmarshaling
│   ├── Validation
│   └── ACK Response
├── Data Queue
│   ├── Queue Buffer (100 packets)
│   ├── Producer (Incoming Connections)
│   └── Consumer (Data Processing)
└── Device Management
    ├── Device Status Tracking
    ├── Connection Monitoring
    └── Last Seen Tracking
```

**设计特点**:
- 异步数据处理
- 队列缓冲防止阻塞
- 自动连接管理
- 设备状态自动追踪

### 3. 数据采集器模块

```
DataCollector
├── Data Collection
│   ├── Sensor Data Points
│   ├── Hash Calculation
│   └── Storage
├── Metrics Calculation
│   ├── Average
│   ├── Min/Max
│   ├── Standard Deviation
│   └── Sample Count
└── Query Interface
    ├── GetCollectedData()
    └── GetAggregatedMetrics()
```

**设计特点**:
- 实时数据采集
- 自动统计指标计算
- 内存高效存储
- 线程安全访问

### 4. 区块链模块

```
BlockchainHandler
├── Chain Management
│   ├── Block Structure
│   │   ├── Index
│   │   ├── Timestamp
│   │   ├── Transactions
│   │   ├── Hash Chain
│   │   └── Nonce
│   ├── Genesis Block
│   └── Block Packing
├── Data Recording
│   ├── Pending Records
│   ├── Confirmation
│   └── Hash Calculation
└── Chain Verification
    ├── Hash Verification
    └── Link Verification
```

**设计特点**:
- SHA256哈希链
- 自动块打包
- 交易状态追踪
- 链完整性验证

### 5. 算力中心模块

```
ComputeCenter
├── Task Management
│   ├── Task Queue (100 tasks)
│   ├── Task Tracking
│   └── Status Management
├── Worker Pool
│   ├── Worker Threads (configurable)
│   ├── Task Distribution
│   └── Result Caching
├── Supported Operations
│   ├── analyze (数据分析)
│   ├── predict (趋势预测)
│   └── aggregate (数据聚合)
└── Metrics
    ├── Completed Tasks
    ├── Failed Tasks
    └── Success Rate
```

**设计特点**:
- 线程池架构
- 异步任务处理
- 支持多种任务类型
- 性能指标收集

## 数据流

### 1. 数据接收流程

```
┌─────────────────┐
│ Adapter/Client  │
│  (端口50001)    │
└────────┬────────┘
         │ TCP连接
         ▼
┌─────────────────────────────┐
│  DataHandler.acceptConn()   │
│  - 接受连接                 │
│  - 创建处理线程             │
└────────┬────────────────────┘
         │
         ▼
┌──────────────────────────────┐
│ handleConnection()           │
│ - 读取长度前缀 (4字节)       │
│ - 读取JSON数据               │
│ - 验证数据有效性             │
└────────┬─────────────────────┘
         │
         ▼
┌──────────────────────────────┐
│ json.Unmarshal()             │
│ - 解析为DataPacket           │
│ - 解析传感器数据             │
└────────┬─────────────────────┘
         │
         ▼
┌──────────────────────────────┐
│ taskQueue <- packet          │
│ 将数据放入处理队列           │
└────────┬─────────────────────┘
         │
         ▼
┌──────────────────────────────┐
│ 发送ACK响应                  │
│ (0x00 0x00 0x00 0x02 0x00 0x01)
└──────────────────────────────┘
```

### 2. 数据处理流程

```
┌─────────────────────────────┐
│ processDataQueue()          │
│ 处理队列中的包              │
└────────┬────────────────────┘
         │
         ▼
┌─────────────────────────────┐
│ processDataPacket()         │
│ - 更新设备状态              │
│ - 触发回调函数              │
└────────┬────────────────────┘
         │
      ┌──┴──┬───────────┬────────────┐
      │     │           │            │
      ▼     ▼           ▼            ▼
   ┌────┐ ┌──────────┐ ┌────────┐ ┌──────────┐
   │采集│ │更新OPC UA│ │区块链  │ │计算任务  │
   │数据│ │节点      │ │记录    │ │提交      │
   └────┘ └──────────┘ └────────┘ └──────────┘
      │     │           │            │
      └──┬──┴───────────┴────────────┘
         │
         ▼
   ┌──────────────────┐
   │ 异步并行处理完成 │
   └──────────────────┘
```

### 3. OPC UA节点更新流程

```
┌──────────────────┐
│ updateSensorNode │
│ (sensorData)     │
└────────┬─────────┘
         │
         ▼
┌─────────────────────────────┐
│ 构造NodeID                  │
│ device_001_temp_sensor_01   │
└────────┬────────────────────┘
         │
         ▼
┌─────────────────────────────┐
│ 检查节点是否存在             │
└────┬──────────────┬──────────┘
     │ 存在         │ 不存在
     │              ▼
     │       ┌────────────────┐
     │       │ 创建新节点     │
     │       └────────┬───────┘
     │                │
     └────────┬───────┘
              │
              ▼
       ┌────────────────────┐
       │ 更新节点值         │
       │ Value = 65.5       │
       │ Timestamp = now()  │
       └────────────────────┘
```

## 扩展性

### 1. 添加新的数据处理器

```go
type CustomProcessor struct {
    // 自定义字段
}

func (p *CustomProcessor) Process(packet *DataPacket) error {
    // 实现处理逻辑
    return nil
}

// 在main中集成
dataHandler.SetDataReceivedCallback(customProcessor.Process)
```

### 2. 支持新的数据类型

```go
// 在model/data.go中定义新类型
type CustomData struct {
    // 自定义字段
}

// 在collector中添加处理
func (dc *DataCollector) ProcessCustomData(data *CustomData) {
    // 处理逻辑
}
```

### 3. 添加新的计算任务

```go
// 在ComputeCenter中添加新任务类型
case "custom_analysis":
    result, err = cc.customAnalysis(task.Input)
```

### 4. 数据库集成

```go
type DatabaseHandler struct {
    db *sql.DB
    // 数据库连接和操作
}

func (dh *DatabaseHandler) SaveData(data *CollectedDataPoint) error {
    // 保存到数据库
    return nil
}
```

## 安全考虑

### 1. 网络安全

**当前**:
- TCP明文传输
- 无身份认证

**建议改进**:
```
1. 启用TLS/SSL
2. 添加API认证
3. 实现请求签名
4. 添加速率限制
```

### 2. 数据安全

**当前**:
- 内存存储
- 可选哈希校验

**建议改进**:
```
1. 数据加密存储
2. 敏感信息脱敏
3. 审计日志完整性保护
4. 备份加密
```

### 3. 应用安全

**当前**:
- 基础输入验证
- 日志记录

**建议改进**:
```
1. SQL注入防护
2. 路径遍历防护
3. 内存安全检查
4. 代码安全审查
```

## 性能优化建议

### 1. 内存优化

```go
// 使用对象池减少GC压力
type PacketPool struct {
    packets chan *DataPacket
}

// 定时清理过期数据
ticker := time.NewTicker(1 * time.Hour)
```

### 2. 并发优化

```go
// 使用sync.Pool
var bufferPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}
```

### 3. 网络优化

```go
// 增加缓冲区大小
conn.SetReadBuffer(2097152)  // 2MB

// 启用TCP_NODELAY
conn.(*net.TCPConn).SetNoDelay(true)
```

## 监控和调试

### 1. 性能监控

```go
import _ "net/http/pprof"

// 启用pprof
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()

// 访问: http://localhost:6060/debug/pprof
```

### 2. 日志级别配置

```go
// 生产环境
logger.Log.SetLevel(logrus.WarnLevel)

// 开发环境
logger.Log.SetLevel(logrus.DebugLevel)
```

### 3. 指标导出

```go
// 集成Prometheus
import "github.com/prometheus/client_golang/prometheus"

// 导出自定义指标
var (
    packetsReceived = prometheus.NewCounter(...)
    dataPoints = prometheus.NewGauge(...)
)
```

---

**文档完整，设计经过验证** ✅
