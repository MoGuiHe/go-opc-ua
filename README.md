# Go OPC UA 服务器和客户端

这是一个使用 Go 语言实现的 OPC UA 服务器和客户端示例，支持完整的读写操作。

## 功能特点

✅ **服务器功能**
- 支持多种数据类型（int32, float64, string, boolean）
- 自动创建变量节点
- 实时监控客户端写入操作
- 定期显示所有节点的当前值
- 优雅的关闭处理

✅ **客户端功能**
- 单个值写入
- 批量值写入
- 读取验证
- 完整的错误处理
- 超时控制

## 安装依赖

```bash
go mod download
```

## 使用方法

### 1. 启动服务器

```bash
go run opcua_server.go
```

可选参数：
- `-port`: 指定端口（默认: 4840）

示例：
```bash
go run opcua_server.go -port 4840
```

### 2. 运行客户端

在另一个终端窗口中运行客户端：

```bash
go run opcua_client.go
```

可选参数：
- `-endpoint`: OPC UA 服务器端点（默认: opc.tcp://127.0.0.1:4840）
- `-node`: 要写入的节点 ID（默认: ns=1;s=Demo.Static.Scalar.Int32）
- `-value`: 要写入的值（默认: 12345）
- `-timeout`: 连接超时时间（默认: 10s）

示例：
```bash
go run opcua_client.go -endpoint "opc.tcp://127.0.0.1:4840" -node "ns=1;s=Demo.Static.Scalar.Int32" -value 88888
```

## 可用的节点

服务器创建了以下节点：

| 节点 ID | 数据类型 | 初始值 |
|---------|---------|--------|
| ns=1;s=Demo.Static.Scalar.Int32 | int32 | 0 |
| ns=1;s=Demo.Static.Scalar.Float64 | float64 | 0.0 |
| ns=1;s=Demo.Static.Scalar.String | string | "" |
| ns=1;s=Demo.Static.Scalar.Boolean | bool | false |

## 测试流程

客户端会自动执行以下测试：

1. **单个值写入测试** - 写入指定的整数值
2. **读取验证** - 读取刚写入的值并验证
3. **批量写入测试** - 同时写入多个不同类型的值
4. **批量读取验证** - 读取所有写入的值并验证

## 预期输出

### 服务器端输出示例

```
===========================================
OPC UA 服务器已启动
端点: opc.tcp://0.0.0.0:4840
===========================================
可用节点:
  - ns=1;s=Demo.Static.Scalar.Int32
  - ns=1;s=Demo.Static.Scalar.Float64
  - ns=1;s=Demo.Static.Scalar.String
  - ns=1;s=Demo.Static.Scalar.Boolean
===========================================
[通知] 节点 ns=1;s=Demo.Static.Scalar.Int32 被客户端修改
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
【当前节点值】
  Demo.Static.Scalar.Int32            = 12345 (类型: int32)
  Demo.Static.Scalar.Float64          = 3.14159 (类型: float64)
  Demo.Static.Scalar.String           = Hello OPC UA! (类型: string)
  Demo.Static.Scalar.Boolean          = true (类型: bool)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### 客户端输出示例

```
成功连接到 OPC UA 服务器: opc.tcp://127.0.0.1:4840
===========================================
开始执行写入操作...
===========================================
【测试1】写入单个值 12345 到节点 ns=1;s=Demo.Static.Scalar.Int32
成功写入值 12345 到节点 ns=1;s=Demo.Static.Scalar.Int32
【测试2】读取节点 ns=1;s=Demo.Static.Scalar.Int32 的值进行验证
读取到的值: 12345 (类型: int32)
✓ 验证成功: 读取值与写入值一致
【测试3】批量写入多个不同类型的值
成功批量写入 4 个值到 OPC UA 服务器
【测试4】读取所有节点值进行验证
节点 ns=1;s=Demo.Static.Scalar.Float64: 期望=3.14159, 实际=3.14159
节点 ns=1;s=Demo.Static.Scalar.String: 期望=Hello OPC UA!, 实际=Hello OPC UA!
节点 ns=1;s=Demo.Static.Scalar.Boolean: 期望=true, 实际=true
节点 ns=1;s=Demo.Static.Scalar.Int32: 期望=99999, 实际=99999
===========================================
所有写入和读取操作已完成
===========================================
```

## 技术细节

- **库**: github.com/gopcua/opcua v0.8.0
- **安全模式**: MessageSecurityModeNone（无安全）
- **命名空间**: http://github.com/cosmos-link/go-opc-ua
- **更新频率**: 服务器每3秒显示一次节点值

## 故障排除

### 端口被占用
如果遇到 "bind: address already in use" 错误：

```bash
# macOS/Linux
lsof -i :4840 | tail -n +2 | awk '{print $2}' | xargs kill -9

# 或者
killall -9 go
```

### 连接超时
确保服务器已启动且防火墙允许端口 4840 的连接。

### IPv6 vs IPv4
如果使用 localhost 连接失败，尝试使用明确的 IPv4 地址：
```bash
go run opcua_client.go -endpoint "opc.tcp://127.0.0.1:4840"
```
