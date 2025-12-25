# OPC UA 服务器 - 接口规范文档

本文档定义了与OPC UA服务器交互的数据格式和协议。

## 目录

1. [通信协议](#通信协议)
2. [数据接收接口](#数据接收接口)
3. [OPC UA节点结构](#opcua节点结构)
4. [示例代码](#示例代码)
5. [错误处理](#错误处理)

## 通信协议

### TCP连接

- **地址**: 0.0.0.0:50001 (可配置)
- **协议**: TCP/IP
- **数据格式**: JSON
- **编码**: UTF-8
- **包格式**: `[4字节长度前缀][JSON数据]`

### 包结构

```
┌─────────────────┬──────────────────────┐
│  4字节长度前缀   │    JSON数据体       │
│  (大端序)        │   (UTF-8编码)      │
└─────────────────┴──────────────────────┘
```

### 握手过程

```
客户端                          服务器
  │                              │
  ├─── TCP Connect ─────────────>│
  │                              │
  ├─── 发送数据包 ───────────────>│
  │                              │
  │<───── ACK (0x000002,0x01) ───┤
  │                              │
  └────────── ... ──────────────>│
```

## 数据接收接口

### 请求格式

**端点**: `localhost:50001` (TCP)

**请求头**: 4字节长度前缀 + JSON正文

**请求体**:

```json
{
  "packet_id": "string",           // 必需: 包的唯一标识
  "source_type": "string",         // 必需: 来源类型 (adapter/mqtt/...)
  "protocol": "string",            // 必需: 协议 (opcua)
  "timestamp": "string",           // 必需: ISO8601时间戳
  "data": [                         // 必需: 传感器数据数组
    {
      "device_id": "string",       // 必需: 设备ID
      "sensor_id": "string",       // 必需: 传感器ID
      "data_type": "string",       // 必需: 数据类型 (temperature/pressure/...)
      "value": number,             // 必需: 数值
      "unit": "string",            // 必需: 单位
      "status": "string",          // 可选: normal/warning/error
      "timestamp": "string",       // 必需: ISO8601时间戳
      "raw_data": "string"         // 可选: 原始数据
    }
  ],
  "hash": "string"                 // 可选: 数据校验哈希
}
```

### 响应格式

**ACK响应**: 6字节

```
0x00 0x00 0x00 0x02 0x00 0x01
│    │    │    │    │    └─ 响应码 (01=成功)
│    │    │    │    └────── 保留
│    │    │    └─────────── 长度低位
│    │    └──────────────── 长度中位
└─────────────────────────── 长度高位和最高位
```

### 字段说明

#### packet_id (字符串)

数据包的唯一标识，格式建议: `pkt_{序号}_{时间戳}`

示例: `pkt_001_20240101_120000`

#### source_type (字符串)

数据来源类型

| 值 | 说明 |
|----|------|
| `adapter` | 适配器层 |
| `mqtt` | MQTT协议 |
| `modbus` | Modbus协议 |
| `can` | CAN总线 |

#### protocol (字符串)

协议类型

| 值 | 说明 |
|----|------|
| `opcua` | OPC UA协议 |
| `mqtt` | MQTT (经过适配器转换) |

#### data_type (字符串)

传感器数据类型

| 值 | 单位示例 | 说明 |
|-----|---------|------|
| `temperature` | °C, °F, K | 温度 |
| `pressure` | kPa, bar, psi | 压力 |
| `humidity` | % | 湿度 |
| `vibration` | mm/s, g | 振动 |
| `flow_rate` | L/min, m³/h | 流速 |
| `voltage` | V | 电压 |
| `current` | A | 电流 |
| `power` | W, kW | 功率 |
| `speed` | rpm, rad/s | 转速 |
| `position` | mm, m | 位置 |

#### status (字符串)

传感器状态

| 值 | 说明 |
|----|------|
| `normal` | 正常 |
| `warning` | 警告 (接近上下限) |
| `error` | 错误 (超出范围) |
| `offline` | 离线 |

#### timestamp (字符串)

ISO 8601格式时间戳

示例: `2024-01-01T12:00:00Z` 或 `2024-01-01T12:00:00+08:00`

## OPC UA节点结构

### 节点分层

```
Root (Root)
├── Devices (对象)
│   ├── machine_001 (对象)
│   │   ├── temperature (变量, Float, R)
│   │   ├── pressure (变量, Float, R)
│   │   ├── humidity (变量, Float, R)
│   │   └── status (变量, String, R)
│   ├── machine_002 (对象)
│   └── ...
├── Sensors (对象)
│   ├── temperature_devices (对象)
│   │   ├── temp_sensor_01 (变量, Float, R)
│   │   └── ...
│   ├── pressure_devices (对象)
│   │   └── ...
│   └── ...
└── Status (对象)
    ├── ServerStatus (变量, String, R)
    ├── ConnectedDevices (变量, Int, R)
    ├── DataPacketsReceived (变量, Int, R)
    └── LastUpdate (变量, DateTime, R)
```

### 变量属性

| 属性 | 说明 |
|------|------|
| NodeID | OPC UA节点标识符 |
| DisplayName | 显示名称 |
| DataType | 数据类型 |
| ValueRank | 值排名 (0=标量, 1+=数组) |
| AccessLevel | 访问权限 (R=读, W=写) |
| Value | 当前值 |
| Timestamp | 最后更新时间 |

### 数据类型映射

| JSON类型 | OPC UA类型 |
|---------|-----------|
| number (整数) | Int32 / Int64 |
| number (浮点) | Float / Double |
| string | String |
| boolean | Boolean |
| null | Null |

## 示例代码

### Python 客户端

```python
import json
import socket
import struct
from datetime import datetime

class OPCUAClient:
    def __init__(self, host='localhost', port=50001):
        self.host = host
        self.port = port
        self.socket = None
    
    def connect(self):
        """连接到服务器"""
        self.socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        self.socket.connect((self.host, self.port))
        print(f"Connected to {self.host}:{self.port}")
    
    def send_data(self, packet_id, devices_data):
        """发送数据包
        
        Args:
            packet_id (str): 包ID
            devices_data (list): 设备数据列表
                [
                    {
                        'device_id': 'machine_001',
                        'sensors': [
                            {
                                'sensor_id': 'temp_01',
                                'data_type': 'temperature',
                                'value': 65.5,
                                'unit': '°C'
                            }
                        ]
                    }
                ]
        """
        sensor_data = []
        for device in devices_data:
            for sensor in device['sensors']:
                sensor_data.append({
                    'device_id': device['device_id'],
                    'sensor_id': sensor['sensor_id'],
                    'data_type': sensor['data_type'],
                    'value': sensor['value'],
                    'unit': sensor['unit'],
                    'status': 'normal',
                    'timestamp': datetime.now().isoformat() + 'Z',
                    'raw_data': str(sensor['value'])
                })
        
        packet = {
            'packet_id': packet_id,
            'source_type': 'adapter',
            'protocol': 'opcua',
            'timestamp': datetime.now().isoformat() + 'Z',
            'data': sensor_data
        }
        
        json_data = json.dumps(packet).encode('utf-8')
        length_header = struct.pack('>I', len(json_data))
        
        self.socket.sendall(length_header + json_data)
        
        # 接收ACK
        ack = self.socket.recv(6)
        if len(ack) == 6 and ack[5] == 0x01:
            print(f"✓ Packet {packet_id} sent and confirmed")
            return True
        else:
            print(f"✗ Send failed: {ack.hex()}")
            return False
    
    def close(self):
        """关闭连接"""
        if self.socket:
            self.socket.close()
            print("Disconnected")

# 使用示例
if __name__ == '__main__':
    client = OPCUAClient()
    client.connect()
    
    devices_data = [
        {
            'device_id': 'machine_001',
            'sensors': [
                {'sensor_id': 'temp_01', 'data_type': 'temperature', 'value': 68.5, 'unit': '°C'},
                {'sensor_id': 'press_01', 'data_type': 'pressure', 'value': 102.5, 'unit': 'kPa'}
            ]
        },
        {
            'device_id': 'machine_002',
            'sensors': [
                {'sensor_id': 'temp_02', 'data_type': 'temperature', 'value': 71.0, 'unit': '°C'}
            ]
        }
    ]
    
    client.send_data('pkt_001_20240101_120000', devices_data)
    client.close()
```

### Go 客户端

```go
package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type SensorData struct {
	DeviceID  string    `json:"device_id"`
	SensorID  string    `json:"sensor_id"`
	DataType  string    `json:"data_type"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
	Status    string    `json:"status"`
	Timestamp string    `json:"timestamp"`
	RawData   string    `json:"raw_data"`
}

type DataPacket struct {
	PacketID   string       `json:"packet_id"`
	SourceType string       `json:"source_type"`
	Protocol   string       `json:"protocol"`
	Timestamp  string       `json:"timestamp"`
	Data       []SensorData `json:"data"`
	Hash       string       `json:"hash"`
}

func sendToOPCUA(host string, port string, packet *DataPacket) error {
	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		return err
	}
	defer conn.Close()
	
	jsonData, _ := json.Marshal(packet)
	length := len(jsonData)
	
	// 发送长度前缀
	lengthBytes := []byte{
		byte((length >> 24) & 0xFF),
		byte((length >> 16) & 0xFF),
		byte((length >> 8) & 0xFF),
		byte(length & 0xFF),
	}
	
	conn.Write(lengthBytes)
	conn.Write(jsonData)
	
	// 接收ACK
	ack := make([]byte, 6)
	conn.Read(ack)
	
	fmt.Printf("✓ Data sent: %s\n", packet.PacketID)
	return nil
}
```

### JavaScript/Node.js 客户端

```javascript
const net = require('net');

class OPCUAClient {
    constructor(host = 'localhost', port = 50001) {
        this.host = host;
        this.port = port;
        this.socket = null;
    }
    
    connect() {
        return new Promise((resolve, reject) => {
            this.socket = net.createConnection(this.port, this.host, () => {
                console.log(`Connected to ${this.host}:${this.port}`);
                resolve();
            });
            this.socket.on('error', reject);
        });
    }
    
    sendData(packetId, sensorsData) {
        return new Promise((resolve, reject) => {
            const packet = {
                packet_id: packetId,
                source_type: 'adapter',
                protocol: 'opcua',
                timestamp: new Date().toISOString(),
                data: sensorsData
            };
            
            const jsonData = JSON.stringify(packet);
            const buffer = Buffer.from(jsonData, 'utf-8');
            const lengthHeader = Buffer.alloc(4);
            lengthHeader.writeUInt32BE(buffer.length, 0);
            
            this.socket.write(Buffer.concat([lengthHeader, buffer]));
            
            // 接收ACK
            this.socket.once('data', (ack) => {
                if (ack.length === 6 && ack[5] === 0x01) {
                    console.log(`✓ Packet ${packetId} sent`);
                    resolve(true);
                } else {
                    reject(new Error('Send failed'));
                }
            });
        });
    }
    
    close() {
        if (this.socket) {
            this.socket.end();
            console.log('Disconnected');
        }
    }
}

// 使用示例
async function main() {
    const client = new OPCUAClient();
    await client.connect();
    
    const sensorsData = [
        {
            device_id: 'machine_001',
            sensor_id: 'temp_01',
            data_type: 'temperature',
            value: 68.5,
            unit: '°C',
            status: 'normal',
            timestamp: new Date().toISOString(),
            raw_data: '68.5'
        }
    ];
    
    await client.sendData('pkt_001_20240101_120000', sensorsData);
    client.close();
}

main().catch(console.error);
```

## 错误处理

### 常见错误码

| 错误码 | 说明 | 处理方案 |
|--------|------|---------|
| 连接拒绝 | 服务器未运行或端口错误 | 检查服务状态和端口配置 |
| 超时 | 网络延迟或服务器繁忙 | 增加超时时间或重试 |
| 数据格式错误 | JSON格式不正确 | 验证数据格式 |
| 数据包过大 | 超过1MB限制 | 减小单个包的大小 |

### 最佳实践

1. **错误重试**: 在网络错误时进行指数退避重试
2. **超时设置**: 建议设置5-10秒的连接超时
3. **数据验证**: 发送前验证数据格式和范围
4. **日志记录**: 记录所有发送和接收的数据
5. **心跳检测**: 定期发送心跳包检测连接状态

## 相关资源

- [README.md](README.md) - 项目概览
- [DEPLOYMENT.md](DEPLOYMENT.md) - 部署指南
- [test_client.py](test_client.py) - Python测试客户端
