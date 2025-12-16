module github.com/cosmos-link/go-opc-ua

go 1.23

// 为了兼容无法访问 GitHub 的网络环境，当前只保留 OPC UA 依赖。
// 其它协议（MQTT/Modbus/WebSocket/S7 等）的代码仍然保留，但在默认构建中使用占位实现，
// 不强制依赖对应的第三方库，避免 go 命令拉取失败。

require github.com/gopcua/opcua v0.8.0

require github.com/google/uuid v1.6.0 // indirect
