# Python OPC UA Server

这是一个生产级别的OPC UA服务器，用于工厂数据采集和监控系统。

## 功能特性

### 核心功能
- **OPC UA服务器**: 提供标准OPC UA接口，供工业客户端连接
- **多端口TCP监听**: 监听50001-50099共99个端口，接收来自适配器层的数据
- **数据持久化**: SQLite数据库存储传感器数据和告警记录
- **告警系统**: 实时监控温度和压力，超出阈值时自动告警
- **客户端连接管理**: 追踪连接的客户端数量和状态
- **日志系统**: 详细的操作日志记录到文件和控制台

### 支持的数据类型
- 温度传感器数据（°C）
- 压力传感器数据（kPa）
- 传感器ID
- 区块链数据
- 计算中心数据

## 项目结构

```
python-opcua-server/
├── server.py           # 主服务器实现
├── config.py           # 配置管理模块
├── data_store.py       # 数据存储模块
├── test_client.py      # 测试客户端
├── config.json         # 配置文件
├── requirements.txt    # Python依赖
└── README.md          # 说明文档
```

## 安装

### 前置要求
- Python 3.7+
- pip包管理器

### 步骤

1. 克隆或下载项目
```bash
cd python-opcua-server
```

2. 安装依赖
```bash
pip install -r requirements.txt
```

## 使用

### 启动服务器

```bash
python server.py
```

服务器将：
- 在 `opc.tcp://0.0.0.0:4840/freeopcua/server/` 启动OPC UA服务器
- 监听 50001-50099 端口接收TCP数据
- 自动创建数据库文件 `factory_data.db`
- 生成日志文件 `server.log`

### 配置

编辑 `config.json` 文件来自定义：
- OPC UA端点和命名空间
- TCP端口范围
- 日志级别
- 告警阈值
- 数据库文件位置

### 数据格式

发送给服务器的数据应为JSON格式：

```json
{
  "sensor_id": 1,
  "temperature": 25.5,
  "pressure": 1013.25,
  "blockchain_data": "block_hash_value",
  "compute_center": 42.5
}
```

所有字段都是可选的。服务器会自动添加时间戳。

### 测试

运行测试客户端：

```bash
python test_client.py
```

这将运行多个测试场景：
- 单个客户端数据发送
- 多个并发客户端
- 无效JSON处理

## OPC UA变量结构

服务器提供以下OPC UA变量：

```
Factory/
├── Temperature/
│   ├── Value        # 温度值
│   └── LastUpdate   # 最后更新时间
├── Pressure/
│   ├── Value        # 压力值
│   └── LastUpdate   # 最后更新时间
├── Sensor/
│   └── ID           # 传感器ID
├── Blockchain/
│   ├── Data         # 区块链数据
│   └── LastUpdate   # 最后更新时间
├── ComputeCenter/
│   ├── Value        # 计算中心数据
│   └── LastUpdate   # 最后更新时间
└── System/
    ├── Status              # 服务器状态
    ├── ConnectedClients    # 连接的客户端数
    └── LastUpdate         # 最后更新时间
```

## 数据库表

### sensor_data 表
存储所有传感器数据：
- id: 数据ID
- timestamp: 数据时间戳
- sensor_id: 传感器ID
- temperature: 温度值
- pressure: 压力值
- blockchain_data: 区块链数据
- compute_center: 计算中心值
- raw_data: 原始JSON数据

### alerts 表
存储告警记录：
- id: 告警ID
- timestamp: 告警时间戳
- alert_type: 告警类型 (TEMP_HIGH, TEMP_LOW, PRESSURE_HIGH, PRESSURE_LOW)
- message: 告警信息
- sensor_id: 传感器ID
- value: 实际值
- threshold: 阈值

## 日志

服务器日志同时输出到：
- 控制台 (实时查看)
- `server.log` 文件 (持久化保存)

日志级别：
- INFO: 信息日志
- WARNING: 告警日志
- ERROR: 错误日志

## 性能指标

- 支持99个并发TCP连接
- TCP缓冲区大小: 1024字节
- 单个连接超时: 30秒
- 数据持久化: SQLite (支持高并发读写)

## 未来扩展

- [ ] MQTT协议支持（通过中间适配器层）
- [ ] 数据加密和认证
- [ ] 性能监控和统计
- [ ] Web管理界面
- [ ] 远程配置更新

## 注意事项

1. **生产部署**：建议使用Linux系统，网络隔离的工业网络
2. **数据备份**：定期备份 `factory_data.db` 数据库文件
3. **日志管理**：监控 `server.log` 文件大小，定期清理
4. **安全性**：默认不开启OPC UA安全认证，生产环境应启用
5. **登录和直播**：由其他专用服务器处理，与本服务器分离

## 支持

如有问题，请检查：
1. 日志文件 `server.log` 中的错误信息
2. `config.json` 配置是否正确
3. 网络连接是否正常
4. 防火墙是否开放了对应端口