package model

import "time"

// SensorData 传感器数据结构
type SensorData struct {
	DeviceID  string    `json:"device_id"` // 设备ID
	SensorID  string    `json:"sensor_id"` // 传感器ID
	DataType  string    `json:"data_type"` // 数据类型 (temperature, pressure, etc.)
	Value     float64   `json:"value"`     // 数值
	Unit      string    `json:"unit"`      // 单位
	Timestamp time.Time `json:"timestamp"` // 时间戳
	Status    string    `json:"status"`    // 状态 (normal, warning, error)
	RawData   string    `json:"raw_data"`  // 原始数据
}

// DataPacket 数据包结构（来自适配器层）
type DataPacket struct {
	PacketID   string       `json:"packet_id"`   // 包ID
	SourceType string       `json:"source_type"` // 源类型 (adapter, mqtt, etc.)
	Protocol   string       `json:"protocol"`    // 协议 (opcua, mqtt, etc.)
	Data       []SensorData `json:"data"`        // 传感器数据
	Timestamp  time.Time    `json:"timestamp"`   // 包时间戳
	Hash       string       `json:"hash"`        // 数据哈希
}

// OPCUAVariable OPC UA变量节点
type OPCUAVariable struct {
	NodeID      string      `json:"node_id"`      // OPC UA节点ID
	Name        string      `json:"name"`         // 变量名称
	Description string      `json:"description"`  // 描述
	DataType    string      `json:"data_type"`    // 数据类型
	Value       interface{} `json:"value"`        // 当前值
	Writable    bool        `json:"writable"`     // 是否可写
	LastUpdated time.Time   `json:"last_updated"` // 最后更新时间
}

// DeviceStatus 设备状态
type DeviceStatus struct {
	DeviceID  string                    `json:"device_id"`
	Name      string                    `json:"name"`
	Status    string                    `json:"status"` // online, offline, error
	LastSeen  time.Time                 `json:"last_seen"`
	Variables map[string]*OPCUAVariable `json:"variables"`
}
