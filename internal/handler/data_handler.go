package handler

import (
	"encoding/json"
	"io"
	"net"
	"sync"
	"time"

	"github.com/yuku-tech/go-opcua-server/internal/logger"
	"github.com/yuku-tech/go-opcua-server/internal/model"
)

// DataHandler 处理来自适配器层的数据
type DataHandler struct {
	mu                 sync.RWMutex
	deviceStatus       map[string]*model.DeviceStatus
	dataQueue          chan *model.DataPacket
	stopChan           chan bool
	onDataReceived     func(*model.DataPacket) error
	listener           net.Listener
	ListenAddr         string
	maxConnections     int
	currentConnections int
	connMutex          sync.Mutex
}

// NewDataHandler 创建新的数据处理器
func NewDataHandler(listenAddr string) *DataHandler {
	return &DataHandler{
		deviceStatus:   make(map[string]*model.DeviceStatus),
		dataQueue:      make(chan *model.DataPacket, 100),
		stopChan:       make(chan bool),
		ListenAddr:     listenAddr,
		maxConnections: 100,
	}
}

// SetDataReceivedCallback 设置数据接收回调
func (dh *DataHandler) SetDataReceivedCallback(callback func(*model.DataPacket) error) {
	dh.onDataReceived = callback
}

// Start 启动数据处理器
func (dh *DataHandler) Start() error {
	listener, err := net.Listen("tcp", dh.ListenAddr)
	if err != nil {
		logger.Log.WithError(err).Errorf("Failed to listen on %s", dh.ListenAddr)
		return err
	}

	dh.listener = listener
	logger.Log.Infof("Data handler listening on %s", dh.ListenAddr)

	go dh.acceptConnections()
	go dh.processDataQueue()

	return nil
}

// acceptConnections 接受客户端连接
func (dh *DataHandler) acceptConnections() {
	for {
		select {
		case <-dh.stopChan:
			dh.listener.Close()
			return
		default:
			conn, err := dh.listener.Accept()
			if err != nil {
				logger.Log.WithError(err).Error("Failed to accept connection")
				continue
			}

			dh.connMutex.Lock()
			if dh.currentConnections >= dh.maxConnections {
				logger.Log.Warn("Max connections reached, closing new connection")
				dh.connMutex.Unlock()
				conn.Close()
				continue
			}
			dh.currentConnections++
			dh.connMutex.Unlock()

			go dh.handleConnection(conn)
		}
	}
}

// handleConnection 处理单个客户端连接
func (dh *DataHandler) handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		dh.connMutex.Lock()
		dh.currentConnections--
		dh.connMutex.Unlock()
	}()

	clientAddr := conn.RemoteAddr().String()
	logger.Log.Infof("Client connected: %s", clientAddr)

	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(time.Minute * 5))

	for {
		// 读取数据长度前缀（4字节）
		lengthBuf := make([]byte, 4)
		_, err := io.ReadFull(conn, lengthBuf)
		if err != nil {
			if err != io.EOF {
				logger.Log.WithError(err).Warnf("Error reading from %s", clientAddr)
			}
			return
		}

		// 解析长度
		dataLen := int(lengthBuf[0])<<24 | int(lengthBuf[1])<<16 | int(lengthBuf[2])<<8 | int(lengthBuf[3])
		if dataLen > 1024*1024 { // 最大1MB
			logger.Log.Warnf("Data packet too large from %s: %d bytes", clientAddr, dataLen)
			return
		}

		// 读取数据
		dataBuf := make([]byte, dataLen)
		_, err = io.ReadFull(conn, dataBuf)
		if err != nil {
			logger.Log.WithError(err).Warnf("Error reading data from %s", clientAddr)
			return
		}

		// 解析JSON数据
		var packet model.DataPacket
		err = json.Unmarshal(dataBuf, &packet)
		if err != nil {
			logger.Log.WithError(err).Warnf("Failed to parse JSON from %s", clientAddr)
			continue
		}

		packet.Timestamp = time.Now()
		logger.Log.Infof("Received data packet from %s: %s (source: %s)", clientAddr, packet.PacketID, packet.SourceType)

		// 发送到数据队列
		select {
		case dh.dataQueue <- &packet:
		case <-dh.stopChan:
			return
		default:
			logger.Log.Warn("Data queue is full, dropping packet")
		}

		// 发送ACK
		ack := []byte{0, 0, 0, 2, 0, 1} // ACK
		conn.Write(ack)

		// 重置读取超时
		conn.SetReadDeadline(time.Now().Add(time.Minute * 5))
	}
}

// processDataQueue 处理数据队列
func (dh *DataHandler) processDataQueue() {
	for {
		select {
		case packet := <-dh.dataQueue:
			dh.processDataPacket(packet)
		case <-dh.stopChan:
			return
		}
	}
}

// processDataPacket 处理单个数据包
func (dh *DataHandler) processDataPacket(packet *model.DataPacket) {
	logger.Log.Infof("Processing data packet: %s with %d sensor readings", packet.PacketID, len(packet.Data))

	// 更新设备状态
	for _, sensorData := range packet.Data {
		dh.updateDeviceStatus(&sensorData)
	}

	// 调用回调函数
	if dh.onDataReceived != nil {
		if err := dh.onDataReceived(packet); err != nil {
			logger.Log.WithError(err).Errorf("Error processing packet %s", packet.PacketID)
		}
	}
}

// updateDeviceStatus 更新设备状态
func (dh *DataHandler) updateDeviceStatus(sensorData *model.SensorData) {
	dh.mu.Lock()
	defer dh.mu.Unlock()

	status, exists := dh.deviceStatus[sensorData.DeviceID]
	if !exists {
		status = &model.DeviceStatus{
			DeviceID:  sensorData.DeviceID,
			Status:    "online",
			Variables: make(map[string]*model.OPCUAVariable),
		}
		dh.deviceStatus[sensorData.DeviceID] = status
	}

	status.LastSeen = time.Now()
	status.Status = "online"

	// 更新变量
	nodeID := sensorData.SensorID
	status.Variables[nodeID] = &model.OPCUAVariable{
		NodeID:      nodeID,
		Name:        sensorData.DataType,
		DataType:    "Float",
		Value:       sensorData.Value,
		LastUpdated: sensorData.Timestamp,
	}

	logger.Log.Debugf("Updated device %s sensor %s: %v %s", sensorData.DeviceID, sensorData.SensorID, sensorData.Value, sensorData.Unit)
}

// GetDeviceStatus 获取设备状态
func (dh *DataHandler) GetDeviceStatus(deviceID string) *model.DeviceStatus {
	dh.mu.RLock()
	defer dh.mu.RUnlock()
	return dh.deviceStatus[deviceID]
}

// GetAllDevices 获取所有设备
func (dh *DataHandler) GetAllDevices() map[string]*model.DeviceStatus {
	dh.mu.RLock()
	defer dh.mu.RUnlock()

	result := make(map[string]*model.DeviceStatus)
	for k, v := range dh.deviceStatus {
		result[k] = v
	}
	return result
}

// Stop 停止数据处理器
func (dh *DataHandler) Stop() {
	close(dh.stopChan)
	if dh.listener != nil {
		dh.listener.Close()
	}
}
