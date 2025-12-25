package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yuku-tech/go-opcua-server/config"
	"github.com/yuku-tech/go-opcua-server/internal/handler"
	"github.com/yuku-tech/go-opcua-server/internal/logger"
	"github.com/yuku-tech/go-opcua-server/internal/model"
	"github.com/yuku-tech/go-opcua-server/internal/server"
)

func main() {
	// 打印开始消息到标准输出
	fmt.Println("Starting OPC UA Server...")
	fmt.Fprintln(os.Stdout, "Test output to stdout")

	// 加载配置
	cfg := config.LoadConfig()
	logger.Log.Infof("Configuration loaded: Endpoint=%s, DataPort=%s", cfg.Endpoint, cfg.DataPort)

	// 创建并初始化OPC UA服务器
	opcuaServer := server.NewOPCUAServer(cfg)

	// 初始化服务器
	if err := opcuaServer.Initialize(); err != nil {
		logger.Log.WithError(err).Fatal("Failed to initialize OPC UA server")
	}

	// 初始化高级功能模块
	dataCollector := handler.NewDataCollector()
	blockchainHandler := handler.NewBlockchainHandler(true) // 启用区块链
	computeCenter := handler.NewComputeCenter(4)            // 4个计算工作线程

	// 启动服务器
	if err := opcuaServer.Start(); err != nil {
		logger.Log.WithError(err).Fatal("Failed to start OPC UA server")
	}

	logger.Log.Info("OPC UA Server started successfully")

	// 添加数据处理回调
	dataHandler := opcuaServer.GetDataHandler()
	dataHandler.SetDataReceivedCallback(func(packet *model.DataPacket) error {
		// 1. 数据采集
		dataCollector.Collect(packet)
		logger.Log.Infof("Data collected: %d sensors", len(packet.Data))

		// 2. 数据上链
		if err := blockchainHandler.RecordData(packet); err != nil {
			logger.Log.WithError(err).Warn("Failed to record data on blockchain")
		}

		// 3. 提交算力中心任务
		if _, err := computeCenter.SubmitTask("analyze", packet); err != nil {
			logger.Log.WithError(err).Warn("Failed to submit compute task")
		}

		return nil
	})

	// 启动状态监控协程
	go monitorStatus(opcuaServer, dataCollector, blockchainHandler, computeCenter)

	// 监听关闭信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Log.Info("Server is running. Press Ctrl+C to stop...")
	<-sigChan
	logger.Log.Info("Received shutdown signal")

	// 优雅关闭
	opcuaServer.Stop()
	logger.Log.Info("Server shutdown completed")
}

// monitorStatus 监控系统状态
func monitorStatus(opcuaServer *server.OPCUAServer, dataCollector *handler.DataCollector,
	blockchainHandler *handler.BlockchainHandler, computeCenter *handler.ComputeCenter) {

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		// 获取各模块状态
		bcStatus := blockchainHandler.GetBlockchainStatus()
		ccStatus := computeCenter.GetCenterStatus()
		collectedData := dataCollector.GetAllCollectedData()

		logger.Log.Infof("=== System Status ===")
		logger.Log.Infof("Blockchain: blocks=%v, pending=%v",
			bcStatus["total_blocks"], bcStatus["pending_records"])
		logger.Log.Infof("Compute Center: completed=%v, failed=%v, success_rate=%.2f%%",
			ccStatus["completed_tasks"], ccStatus["failed_tasks"],
			ccStatus["success_rate"].(float64)*100)
		logger.Log.Infof("Data Collector: collected_devices=%d", len(collectedData))

		// 打印示例数据
		for deviceID, data := range collectedData {
			logger.Log.Debugf("Device %s: %d values collected", deviceID, len(data.Values))
		}
	}
}
