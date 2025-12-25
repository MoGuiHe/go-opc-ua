# OPC UA 服务器 - 快速入门指南

## 5分钟快速开始

### 最快启动方式（Docker Compose）

```bash
cd go-opcua-server
docker-compose up -d
```

✅ 完成！服务器已启动
- OPC UA: http://localhost:4840
- 数据接收: localhost:50001

### 验证服务

```bash
# 查看日志
docker-compose logs -f opcua-server

# 发送测试数据
python3 test_client.py

# 停止服务
docker-compose down
```

---

## 详细安装指南

### 前置要求

选择一种方式：

**方案A: Docker** ✨ 推荐
- Docker Desktop (Windows/Mac) 或 Docker + Docker Compose (Linux)

**方案B: 本地Go**
- Go 1.21+
- Linux/macOS/Windows WSL2

---

## 安装步骤

### 方案A: Docker安装（推荐）

```bash
# 1. 进入项目目录
cd go-opcua-server

# 2. 启动容器
docker-compose up -d

# 3. 查看运行状态
docker-compose ps
# 输出应该显示 opcua-server 为 Up

# 4. 查看日志
docker-compose logs opcua-server

# 5. 测试连接
python3 test_client.py --host localhost --port 50001
```

**停止服务**:
```bash
docker-compose down
```

### 方案B: 本地Go安装

```bash
# 1. 进入项目目录
cd go-opcua-server

# 2. 下载依赖
go mod download

# 3. 编译
chmod +x build.sh
./build.sh

# 4. 运行
./bin/opcua-server
```

**输出示例**:
```
{"level":"info","msg":"Configuration loaded: ...","time":"2024-01-01 12:00:00"}
{"level":"info","msg":"OPC UA Server started at opc.tcp://0.0.0.0:4840","time":"2024-01-01 12:00:01"}
```

---

## 连接服务器

### 使用OPC UA客户端

1. 下载 **UaExpert**（推荐）
   - Windows: https://www.unified-automation.com/products/development-tools/uaexpert
   - Linux/Mac: Web版本可用

2. 创建连接：
   - 地址: `opc.tcp://localhost:4840`
   - 点击 "Connect"

3. 浏览节点结构：
   - 展开 Devices 查看设备
   - 展开 Sensors 查看传感器
   - 查看实时值

### 使用Python客户端

```python
# 发送单个数据包
python3 test_client.py --mode single

# 连续发送数据（测试用）
python3 test_client.py --mode continuous --duration 60 --interval 5
```

### 使用curl命试（验证TCP连接）

```bash
# Linux/Mac
(sleep 1; echo -n "test") | telnet localhost 50001

# Windows
Invoke-WebRequest http://localhost:4840
```

---

## 配置说明

### 环境变量

编辑 `.env` 文件或设置环境变量：

```bash
export OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4840
export DATA_PORT=0.0.0.0:50001
export LOG_LEVEL=info
```

### 配置文件

编辑 `config/config.json`：

```json
{
  "opcua": {
    "endpoint": "opc.tcp://0.0.0.0:4840",
    "listen_port": 4840
  },
  "data_handler": {
    "listen_addr": "0.0.0.0:50001",
    "max_connections": 100
  }
}
```

---

## 发送数据

### Python示例

```python
import json
import socket
import struct
from datetime import datetime

def send_data():
    # 创建数据
    data = {
        "packet_id": "pkt_001_20240101_120000",
        "source_type": "adapter",
        "protocol": "opcua",
        "timestamp": datetime.now().isoformat() + "Z",
        "data": [
            {
                "device_id": "machine_001",
                "sensor_id": "temp_01",
                "data_type": "temperature",
                "value": 68.5,
                "unit": "°C",
                "status": "normal",
                "timestamp": datetime.now().isoformat() + "Z",
                "raw_data": "68.5"
            }
        ]
    }
    
    # 连接
    sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    sock.connect(("localhost", 50001))
    
    # 发送
    json_data = json.dumps(data).encode('utf-8')
    length = struct.pack('>I', len(json_data))
    sock.sendall(length + json_data)
    
    # 接收ACK
    ack = sock.recv(6)
    print(f"Response: {ack.hex()}")
    
    sock.close()

if __name__ == '__main__':
    send_data()
```

### 数据格式

```json
{
  "packet_id": "唯一标识",
  "source_type": "adapter|mqtt|...",
  "protocol": "opcua",
  "timestamp": "ISO8601时间戳",
  "data": [
    {
      "device_id": "设备ID",
      "sensor_id": "传感器ID",
      "data_type": "temperature|pressure|...",
      "value": 数值,
      "unit": "单位",
      "status": "normal|warning|error",
      "timestamp": "时间戳",
      "raw_data": "原始数据"
    }
  ]
}
```

---

## 常见问题

### Q: 无法连接到OPC UA服务器？

A: 检查以下几点：

```bash
# 1. 检查服务是否运行
docker-compose ps
# 或
ps aux | grep opcua-server

# 2. 检查端口是否开放
netstat -an | grep 4840

# 3. 查看日志
docker-compose logs opcua-server
tail -f logs/opcua-server.log
```

### Q: TCP连接超时？

A: 检查防火墙设置：

```bash
# Linux
sudo ufw allow 50001/tcp

# Windows Firewall
netsh advfirewall firewall add rule name="OPCUA" dir=in action=allow protocol=tcp localport=50001
```

### Q: 内存占用过高？

A: 检查日志大小和调整配置：

```bash
# 查看日志大小
du -sh logs/

# 清理日志
rm logs/*.log

# 调整配置中的max_connections
```

### Q: 如何查看接收到的数据？

A: 查看日志文件：

```bash
# 跟踪实时日志
tail -f logs/opcua-server.log

# 搜索特定设备数据
grep "machine_001" logs/opcua-server.log

# 统计接收数据包
grep "Received data packet" logs/opcua-server.log | wc -l
```

---

## 文件说明

| 文件 | 说明 |
|------|------|
| `README.md` | 完整项目说明 |
| `DEPLOYMENT.md` | 部署和运维指南 |
| `API.md` | API接口规范 |
| `ARCHITECTURE.md` | 系统架构设计 |
| `DELIVERY.md` | 项目交付文档 |
| `docker-compose.yml` | Docker Compose配置 |
| `test_client.py` | Python测试客户端 |
| `config/config.json` | 配置示例 |
| `logs/` | 日志文件目录 |

---

## 下一步

### 1. 生产环境部署

参考 [DEPLOYMENT.md](DEPLOYMENT.md) 中的详细步骤

### 2. 集成API开发

参考 [API.md](API.md) 中的接口规范

### 3. 架构理解

参考 [ARCHITECTURE.md](ARCHITECTURE.md) 了解设计细节

### 4. 自定义开发

修改代码以支持：
- 新的数据类型
- 新的协议
- 新的计算任务
- 数据库存储

---

## 获取帮助

1. **查看日志**
   ```bash
   tail -f logs/opcua-server.log
   ```

2. **查看文档**
   - README.md - 整体说明
   - API.md - 接口规范
   - DEPLOYMENT.md - 部署指南

3. **运行测试**
   ```bash
   python3 test_client.py --mode continuous
   ```

4. **联系支持**
   - 查看项目Issue
   - 提交Bug报告

---

## 检查清单

部署前验证：

- [ ] 端口4840和50001未被占用
- [ ] 防火墙已配置允许这些端口
- [ ] Docker/Go已正确安装
- [ ] 有足够的磁盘空间（至少5GB）
- [ ] 网络连接正常

部署后验证：

- [ ] 查看启动日志没有错误
- [ ] 能连接到OPC UA服务器
- [ ] 能发送和接收数据
- [ ] 日志文件正常生成
- [ ] 监控显示正常运行

---

**祝您使用愉快！** 🎉

有任何问题，请查看相关文档或提交Issue。
