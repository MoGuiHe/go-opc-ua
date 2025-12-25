package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/yuku-tech/go-opcua-server/internal/logger"
	"github.com/yuku-tech/go-opcua-server/internal/model"
)

// DataCollector 数据采集器 - 采集机器温度传感器等数据
type DataCollector struct {
	mu              sync.RWMutex
	collectedData   map[string]*CollectedDataPoint // deviceID -> 数据点
	aggregatedData  map[string]*AggregatedMetrics  // deviceID -> 聚合指标
	sampleInterval  time.Duration
	aggregateWindow time.Duration
}

// CollectedDataPoint 采集的单个数据点
type CollectedDataPoint struct {
	DeviceID  string                 `json:"device_id"`
	Timestamp time.Time              `json:"timestamp"`
	Values    map[string]interface{} `json:"values"` // 传感器值映射
	Hash      string                 `json:"hash"`   // 数据哈希
	Source    string                 `json:"source"` // 来源
}

// AggregatedMetrics 聚合指标
type AggregatedMetrics struct {
	DeviceID    string             `json:"device_id"`
	MetricsTime time.Time          `json:"metrics_time"`
	Average     map[string]float64 `json:"average"`      // 平均值
	Min         map[string]float64 `json:"min"`          // 最小值
	Max         map[string]float64 `json:"max"`          // 最大值
	StdDev      map[string]float64 `json:"std_dev"`      // 标准差
	SampleCount int                `json:"sample_count"` // 样本数
}

// NewDataCollector 创建新的数据采集器
func NewDataCollector() *DataCollector {
	return &DataCollector{
		collectedData:   make(map[string]*CollectedDataPoint),
		aggregatedData:  make(map[string]*AggregatedMetrics),
		sampleInterval:  time.Second,
		aggregateWindow: time.Minute,
	}
}

// Collect 采集传感器数据
func (dc *DataCollector) Collect(packet *model.DataPacket) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	for _, sensorData := range packet.Data {
		deviceID := sensorData.DeviceID

		// 创建或更新数据点
		dataPoint := &CollectedDataPoint{
			DeviceID:  deviceID,
			Timestamp: time.Now(),
			Values: map[string]interface{}{
				sensorData.DataType: sensorData.Value,
			},
			Source: packet.SourceType,
		}

		// 计算哈希
		dataPoint.Hash = calculateDataHash(&sensorData)

		// 存储数据
		dc.collectedData[deviceID] = dataPoint

		logger.Log.Debugf("Collected data for device %s: %s = %v",
			deviceID, sensorData.DataType, sensorData.Value)
	}
}

// GetCollectedData 获取采集的数据
func (dc *DataCollector) GetCollectedData(deviceID string) *CollectedDataPoint {
	dc.mu.RLock()
	defer dc.mu.RUnlock()
	return dc.collectedData[deviceID]
}

// GetAllCollectedData 获取所有采集的数据
func (dc *DataCollector) GetAllCollectedData() map[string]*CollectedDataPoint {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	result := make(map[string]*CollectedDataPoint)
	for k, v := range dc.collectedData {
		result[k] = v
	}
	return result
}

// calculateDataHash 计算数据哈希
func calculateDataHash(data *model.SensorData) string {
	hash := sha256.Sum256([]byte(data.RawData))
	return hex.EncodeToString(hash[:])
}

// CalculateMetrics 计算聚合指标
func (dc *DataCollector) CalculateMetrics(deviceID string, values []float64) {
	if len(values) == 0 {
		return
	}

	dc.mu.Lock()
	defer dc.mu.Unlock()

	// 计算基本统计
	sum := 0.0
	min := values[0]
	max := values[0]

	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	avg := sum / float64(len(values))

	// 计算标准差
	varSum := 0.0
	for _, v := range values {
		varSum += (v - avg) * (v - avg)
	}
	variance := varSum / float64(len(values))
	stdDev := sqrt(variance)

	// 存储指标
	metrics := &AggregatedMetrics{
		DeviceID:    deviceID,
		MetricsTime: time.Now(),
		Average: map[string]float64{
			"value": avg,
		},
		Min: map[string]float64{
			"value": min,
		},
		Max: map[string]float64{
			"value": max,
		},
		StdDev: map[string]float64{
			"value": stdDev,
		},
		SampleCount: len(values),
	}

	dc.aggregatedData[deviceID] = metrics

	logger.Log.Infof("Calculated metrics for device %s: avg=%.2f, min=%.2f, max=%.2f, stdDev=%.2f",
		deviceID, avg, min, max, stdDev)
}

// GetAggregatedMetrics 获取聚合指标
func (dc *DataCollector) GetAggregatedMetrics(deviceID string) *AggregatedMetrics {
	dc.mu.RLock()
	defer dc.mu.RUnlock()
	return dc.aggregatedData[deviceID]
}

// sqrt 平方根计算
func sqrt(x float64) float64 {
	if x < 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}
