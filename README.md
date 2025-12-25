# OPC UA 服务器 (Go)

这是一个为宇酷通工厂系统开发的高性能OPC UA服务器，用于数据采集、监控和处理。

## 功能特性

- ✅ **OPC UA服务器实现** - 基于go-opcua库的完整OPC UA协议支持
- ✅ **实时数据接收** - 通过TCP端口50001接收来自Linux上位机/适配器层的数据
- ✅ **数据采集器** - 采集机器温度传感器等实时数据
- ✅ **日志系统** - 完整的JSON格式日志，支持文件和控制台输出
- ✅ **设备管理** - 自动跟踪和管理连接的设备状态
- ✅ **可扩展架构** - 预留MQTT、区块链、数据库等集成接口

## 系统架构

```
Linux上位机/适配器层 
    ↓
  (端口50001 - TCP)
    ↓
┌─────────────────────────────────┐
│  OPC UA Server (Go)             │
├─────────────────────────────────┤
│  ┌─────────────────────────────┐ │
│  │  数据接收处理层             │ │
│  │  (Data Handler)             │ │
│  └─────────────────────────────┘ │
│  ┌─────────────────────────────┐ │
│  │  OPC UA协议层               │ │
│  │  (OPC UA Server)            │ │
│  └─────────────────────────────┘ │
│  ┌─────────────────────────────┐ │
│  │  设备&传感器管理            │ │
│  │  (Device Status Manager)    │ │
│  └─────────────────────────────┘ │
│  ┌─────────────────────────────┐ │
│  │  日志&监控系统              │ │
│  │  (Logging & Monitoring)     │ │
│  └─────────────────────────────┘ │
└─────────────────────────────────┘
    ↓
  工厂客户操作界面
    ↓
登录服务器 + 直播服务器 (其他团队实现)
```

## 项目结构

```
go-opcua-server/
├── cmd/
│   └── main.go              # 应用入口
├── internal/
│   ├── logger/              # 日志模块
│   │   └── logger.go
│   ├── server/              # OPC UA服务器核心
│   │   └── opcua_server.go
│   ├── handler/             # 数据处理器
│   │   └── data_handler.go
│   └── model/               # 数据模型
│       └── data.go
├── config/                  # 配置文件
│   ├── config.go
│   └── config.json
├── go.mod                   # Go模块定义
├── go.sum                   # 依赖版本锁定
├── Dockerfile              # Docker镜像定义
├── docker-compose.yml      # Docker Compose配置
├── build.sh                # 构建脚本
├── run.sh                  # 运行脚本
├── clean.sh                # 清理脚本
└── README.md               # 本文件
```

## 快速开始

### 前置需求

- Go 1.21+
- Linux/macOS/Windows (WSL2推荐)
- Docker & Docker Compose (可选)

### 本地编译和运行

```bash
# 1. 克隆项目（如果需要）
# git clone <project-url>
cd go-opcua-server

# 2. 构建
chmod +x build.sh
./build.sh

# 3. 运行
chmod +x run.sh
./run.sh
```

### 使用Docker运行

```bash
# 构建Docker镜像
docker build -t opcua-server:latest .

# 运行容器
docker run -d \
  --name opcua-server \
  -p 4840:4840 \
  -p 50001:50001 \
  -v $(pwd)/logs:/root/logs \
  opcua-server:latest
```

### 使用Docker Compose运行

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f opcua-server

# 停止服务
docker-compose down
```

## 配置说明

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `OPCUA_ENDPOINT` | OPC UA服务器端点 | `opc.tcp://0.0.0.0:4840` |
| `DATA_PORT` | 数据接收监听地址 | `0.0.0.0:50001` |
| `LOG_LEVEL` | 日志级别 | `info` |

### 配置文件 (config/config.json)

```json
{
  "opcua": {
    "endpoint": "opc.tcp://0.0.0.0:4840",
    "listen_port": 4840
  },
  "data_handler": {
    "listen_addr": "0.0.0.0:50001",
    "max_packet_size": 1048576,
    "max_connections": 100
  }
}
```

## 数据协议

### 数据接收格式 (JSON)

Linux上位机/适配器层通过TCP发送JSON格式的数据包：

```json
{
  "packet_id": "pkt_001_20240101_120000",
  "source_type": "adapter",
  "protocol": "opcua",
  "timestamp": "2024-01-01T12:00:00Z",
  "data": [
    {
      "device_id": "machine_001",
      "sensor_id": "temp_sensor_01",
      "data_type": "temperature",
      "value": 65.5,
      "unit": "°C",
      "status": "normal",
      "timestamp": "2024-01-01T12:00:00Z",
      "raw_data": "65.5"
    }
  ],
  "hash": "abc123..."
}
```

### 数据包字段说明

| 字段 | 说明 | 类型 | 必需 |
|------|------|------|------|
| packet_id | 包唯一标识 | string | ✓ |
| source_type | 来源类型 (adapter/mqtt/...) | string | ✓ |
| protocol | 协议类型 | string | ✓ |
| data | 传感器数据数组 | array | ✓ |
| timestamp | 包时间戳 | string(ISO8601) | ✓ |
| hash | 数据哈希（校验用） | string | ✗ |

### 传感器数据字段说明

| 字段 | 说明 | 类型 | 示例 |
|------|------|------|------|
| device_id | 设备ID | string | `machine_001` |
| sensor_id | 传感器ID | string | `temp_sensor_01` |
| data_type | 数据类型 | string | `temperature` |
| value | 数值 | float64 | `65.5` |
| unit | 单位 | string | `°C` |
| status | 状态 | string | `normal/warning/error` |
| timestamp | 时间戳 | string(ISO8601) | `2024-01-01T12:00:00Z` |
| raw_data | 原始数据 | string | `65.5` |

## OPC UA节点结构

服务器自动创建以下节点结构：

```
Root
├── Devices (对象)
│   ├── machine_001 (对象)
│   │   ├── temp_sensor_01 (变量) → 65.5 °C
│   │   ├── pressure_sensor_01 (变量) → 101.3 kPa
│   │   └── ...
│   ├── machine_002 (对象)
│   └── ...
├── Sensors (对象)
│   ├── temperature (变量)
│   ├── pressure (变量)
│   └── ...
└── Status (对象)
    ├── ServerStatus (变量)
    ├── ConnectedDevices (变量)
    └── ...
```

## 日志文件

日志文件位置: `logs/opcua-server.log`

### 日志格式 (JSON)

```json
{
  "level": "info",
  "msg": "Data handler listening on 0.0.0.0:50001",
  "time": "2024-01-01 12:00:00"
}
```

## 使用示例

### Python客户端 - 发送数据

```python
import json
import socket
import struct
from datetime import datetime

def send_data_to_opcua_server(host='127.0.0.1', port=50001):
    """发送传感器数据到OPC UA服务器"""
    
    # 构造数据包
    data_packet = {
        "packet_id": "pkt_001_20240101_120000",
        "source_type": "adapter",
        "protocol": "opcua",
        "timestamp": datetime.now().isoformat() + "Z",
        "data": [
            {
                "device_id": "machine_001",
                "sensor_id": "temp_sensor_01",
                "data_type": "temperature",
                "value": 65.5,
                "unit": "°C",
                "status": "normal",
                "timestamp": datetime.now().isoformat() + "Z",
                "raw_data": "65.5"
            },
            {
                "device_id": "machine_001",
                "sensor_id": "pressure_sensor_01",
                "data_type": "pressure",
                "value": 101.3,
                "unit": "kPa",
                "status": "normal",
                "timestamp": datetime.now().isoformat() + "Z",
                "raw_data": "101.3"
            }
        ]
    }
    
    # 连接到服务器
    sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    sock.connect((host, port))
    
    # 序列化为JSON
    json_data = json.dumps(data_packet).encode('utf-8')
    
    # 创建带长度前缀的数据包
    data_len = len(json_data)
    length_header = struct.pack('>I', data_len)  # 4字节大端序长度
    
    # 发送
    sock.sendall(length_header + json_data)
    
    # 接收ACK
    ack = sock.recv(6)
    print(f"Received ACK: {ack.hex()}")
    
    sock.close()

if __name__ == "__main__":
    send_data_to_opcua_server()
    print("Data sent successfully!")
```

### 使用OPC UA客户端连接

```bash
# 使用UaExpert或其他OPC UA客户端
# 服务器地址: opc.tcp://localhost:4840
# 浏览节点结构，查看实时数据
```

## 性能指标

- **处理吞吐量**: 支持最多100个并发连接
- **数据包大小**: 支持最大1MB的单个数据包
- **延迟**: <100ms的数据处理延迟
- **内存占用**: 基础内存约50-100MB

## 未来扩展

1. **MQTT支持** - 通过IOT适配器层接收MQTT数据
2. **区块链集成** - 数据上链存证
3. **数据库持久化** - PostgreSQL/MongoDB集成
4. **实时仪表板** - WebSocket推送实时数据
5. **告警系统** - 异常数据检测和告警
6. **数据分析** - 时间序列数据分析
7. **多语言支持** - REST API接口

## 故障排除

### 问题: 无法连接到服务器

```bash
# 检查端口是否开放
netstat -an | grep 4840
netstat -an | grep 50001

# 检查防火墙
sudo ufw status
```

### 问题: 数据未被接收

```bash
# 查看日志
tail -f logs/opcua-server.log

# 检查网络连接
telnet localhost 50001
```

### 问题: 内存占用过高

```bash
# 检查当前内存使用
ps aux | grep opcua-server

# 考虑调整max_connections和queue大小
```

## 开发指南

### 添加新的数据类型

编辑 `internal/model/data.go`:

```go
type CustomData struct {
    ID    string
    Value interface{}
    // ...
}
```

### 添加新的处理器

在 `internal/handler/` 目录创建新文件：

```go
package handler

type CustomHandler struct {
    // ...
}

func (h *CustomHandler) Process(data *model.DataPacket) error {
    // 处理逻辑
    return nil
}
```

### 添加新的日志

```go
import "github.com/yuku-tech/go-opcua-server/internal/logger"

logger.Log.WithError(err).Errorf("Error message: %v", err)
```

## 贡献指南

1. Fork项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启Pull Request

## 许可证

MIT License - 宇酷通

## 联系方式

- 项目维护: 宇酷通团队
- 文档: 见项目Wiki
- Bug报告: 提交Issue

## 更新日志

### v0.1.0 (2024-01-01)
- ✨ 初始版本发布
- ✨ 实现基础OPC UA服务器
- ✨ 实现数据接收处理
- ✨ 实现日志系统
- ✨ Docker支持

## 致谢

- [go-opcua](https://github.com/gopcua/opcua) - OPC UA Go库
- [logrus](https://github.com/sirupsen/logrus) - 日志库
