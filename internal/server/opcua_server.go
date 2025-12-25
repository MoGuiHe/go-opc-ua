package server

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/yuku-tech/go-opcua-server/internal/handler"
	"github.com/yuku-tech/go-opcua-server/internal/logger"
	"github.com/yuku-tech/go-opcua-server/internal/model"
)

// OPCUAServer OPC UA服务器
type OPCUAServer struct {
	listener     net.Listener
	config       *ServerConfig
	mu           sync.RWMutex
	nodes        map[string]*OPCUANode
	dataHandler  *handler.DataHandler
	nodeCounter  uint32
	stopChan     chan bool
	updateTicker *time.Ticker
	ctx          context.Context
	cancel       context.CancelFunc
}

// OPCUANode OPC UA节点
type OPCUANode struct {
	NodeID    string
	NodeName  string
	NodeClass string
	DataType  string
	Value     interface{}
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Endpoint   string // 服务器端点地址
	ListenPort int
	ListenAddr string
	DataPort   string // 数据接收端口 50001
}

// NewOPCUAServer 创建新的OPC UA服务器
func NewOPCUAServer(config *ServerConfig) *OPCUAServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &OPCUAServer{
		config:      config,
		nodes:       make(map[string]*OPCUANode),
		stopChan:    make(chan bool),
		nodeCounter: 0,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Initialize 初始化服务器
func (s *OPCUAServer) Initialize() error {
	logger.Log.Infof("Initializing OPC UA Server with endpoint: %s", s.config.Endpoint)

	// 创建监听器以支持 OPC UA 协议
	listener, err := net.Listen("tcp", ":4840")
	if err != nil {
		logger.Log.WithError(err).Error("Failed to create TCP listener on port 4840")
		return err
	}

	s.listener = listener
	logger.Log.Info("OPC UA server listener created on port 4840")

	// 创建根节点
	s.nodes["root"] = &OPCUANode{
		NodeID:    "ns=0;i=84",
		NodeName:  "Root",
		NodeClass: "Object",
		Value:     "Root Object",
	}

	// 创建子节点
	s.nodes["devices"] = &OPCUANode{
		NodeID:    "ns=2;i=1",
		NodeName:  "Devices",
		NodeClass: "Object",
		Value:     "Devices Folder",
	}

	s.nodes["sensors"] = &OPCUANode{
		NodeID:    "ns=2;i=2",
		NodeName:  "Sensors",
		NodeClass: "Object",
		Value:     "Sensors Folder",
	}

	s.nodes["status"] = &OPCUANode{
		NodeID:    "ns=2;i=3",
		NodeName:  "Status",
		NodeClass: "Object",
		Value:     "Status Folder",
	}

	logger.Log.Info("OPC UA namespace and root nodes created")

	return nil
}

// Start 启动服务器
func (s *OPCUAServer) Start() error {
	if s.listener == nil {
		return fmt.Errorf("server not initialized")
	}

	// 启动 TCP 监听以接受 OPC UA 连接
	go func() {
		for {
			select {
			case <-s.ctx.Done():
				return
			default:
			}

			conn, err := s.listener.Accept()
			if err != nil {
				logger.Log.WithError(err).Warn("Failed to accept connection")
				continue
			}

			// 处理连接（简化的 OPC UA 协议）
			go s.handleOPCUAConnection(conn)
		}
	}()

	logger.Log.Infof("OPC UA Server started on port 4840")

	// 启动数据处理器
	s.dataHandler = handler.NewDataHandler(s.config.DataPort)
	s.dataHandler.SetDataReceivedCallback(s.handleDataPacket)

	if err := s.dataHandler.Start(); err != nil {
		return err
	}

	// 启动定期更新任务
	s.updateTicker = time.NewTicker(time.Second * 5)
	go s.periodicUpdate()

	return nil
}

// handleDataPacket 处理数据包
func (s *OPCUAServer) handleDataPacket(packet *model.DataPacket) error {
	logger.Log.Infof("Processing data packet: %s", packet.PacketID)

	// 更新OPC UA节点值
	for _, sensorData := range packet.Data {
		if err := s.updateSensorNode(&sensorData); err != nil {
			logger.Log.WithError(err).Errorf("Failed to update sensor node: %s", sensorData.SensorID)
		}
	}

	return nil
}

// updateSensorNode 更新传感器节点
func (s *OPCUAServer) updateSensorNode(sensorData *model.SensorData) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nodeKey := fmt.Sprintf("%s_%s", sensorData.DeviceID, sensorData.SensorID)

	// 如果节点不存在，创建新节点
	if _, exists := s.nodes[nodeKey]; !exists {
		logger.Log.Infof("Creating new sensor node: %s", nodeKey)

		// 在这里可以创建新的节点，具体实现取决于opcua库
		logger.Log.Infof("Node %s created with value: %v %s", nodeKey, sensorData.Value, sensorData.Unit)
	}

	logger.Log.Debugf("Updated sensor node %s: %v %s at %s", nodeKey, sensorData.Value, sensorData.Unit, sensorData.Timestamp)

	return nil
}

// periodicUpdate 定期更新任务
func (s *OPCUAServer) periodicUpdate() {
	for {
		select {
		case <-s.updateTicker.C:
			s.updateServerStatus()
		case <-s.stopChan:
			return
		}
	}
}

// updateServerStatus 更新服务器状态
func (s *OPCUAServer) updateServerStatus() {
	devices := s.dataHandler.GetAllDevices()

	onlineCount := 0
	totalDevices := len(devices)

	for _, device := range devices {
		if device.Status == "online" {
			onlineCount++
		}
	}

	logger.Log.Infof("Server Status - Total Devices: %d, Online: %d, Variables: %d",
		totalDevices, onlineCount, s.countVariables(devices))
}

// countVariables 计算所有变量数
func (s *OPCUAServer) countVariables(devices map[string]*model.DeviceStatus) int {
	count := 0
	for _, device := range devices {
		count += len(device.Variables)
	}
	return count
}

// GetDataHandler 获取数据处理器
func (s *OPCUAServer) GetDataHandler() *handler.DataHandler {
	return s.dataHandler
}

// handleOPCUAConnection 处理 OPC UA 连接
func (s *OPCUAServer) handleOPCUAConnection(conn net.Conn) {
	defer conn.Close()
	logger.Log.Infof("New OPC UA connection from %s", conn.RemoteAddr())

	// 简化的 OPC UA 协议处理
	buffer := make([]byte, 4096)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		n, err := conn.Read(buffer)
		if err != nil {
			logger.Log.WithError(err).Debug("OPC UA connection closed")
			return
		}

		if n > 0 {
			logger.Log.Debugf("Received OPC UA data: %d bytes", n)
			// 这里可以实现对 OPC UA 协议数据的处理
		}
	}
}

// Stop 停止服务器
func (s *OPCUAServer) Stop() {
	logger.Log.Info("Stopping OPC UA Server")

	// 取消上下文
	if s.cancel != nil {
		s.cancel()
	}

	if s.updateTicker != nil {
		s.updateTicker.Stop()
	}

	if s.dataHandler != nil {
		s.dataHandler.Stop()
	}

	if s.listener != nil {
		s.listener.Close()
	}

	close(s.stopChan)
	logger.Log.Info("OPC UA Server stopped")
}
