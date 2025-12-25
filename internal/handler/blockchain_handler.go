package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	"github.com/yuku-tech/go-opcua-server/internal/logger"
	"github.com/yuku-tech/go-opcua-server/internal/model"
)

// BlockchainHandler 区块链处理器 - 数据上链存证
type BlockchainHandler struct {
	mu            sync.RWMutex
	blocks        []*Block
	pendingData   []*BlockchainRecord
	enabled       bool
	chainID       string
	nodeID        string
	maxBlockSize  int
	lastBlockHash string
}

// Block 区块结构
type Block struct {
	Index        int64               `json:"index"`
	Timestamp    time.Time           `json:"timestamp"`
	Transactions []*BlockchainRecord `json:"transactions"`
	PreviousHash string              `json:"previous_hash"`
	Hash         string              `json:"hash"`
	Nonce        int64               `json:"nonce"`
}

// BlockchainRecord 区块链记录
type BlockchainRecord struct {
	ID         string            `json:"id"`
	DeviceID   string            `json:"device_id"`
	DataHash   string            `json:"data_hash"`
	Timestamp  time.Time         `json:"timestamp"`
	DataPacket *model.DataPacket `json:"data_packet"`
	Status     string            `json:"status"` // pending, confirmed, failed
	BlockHash  string            `json:"block_hash"`
}

// NewBlockchainHandler 创建新的区块链处理器
func NewBlockchainHandler(enabled bool) *BlockchainHandler {
	bh := &BlockchainHandler{
		blocks:        make([]*Block, 0),
		pendingData:   make([]*BlockchainRecord, 0),
		enabled:       enabled,
		chainID:       "yuku-chain-v1",
		nodeID:        "node-001",
		maxBlockSize:  100,
		lastBlockHash: "genesis",
	}

	if bh.enabled {
		// 创建创世块
		genesisBlock := &Block{
			Index:        0,
			Timestamp:    time.Now(),
			Transactions: make([]*BlockchainRecord, 0),
			PreviousHash: "0",
			Hash:         "genesis",
			Nonce:        0,
		}
		bh.blocks = append(bh.blocks, genesisBlock)
		bh.lastBlockHash = genesisBlock.Hash
		logger.Log.Info("Genesis block created")
	}

	return bh
}

// RecordData 记录数据到区块链
func (bh *BlockchainHandler) RecordData(packet *model.DataPacket) error {
	if !bh.enabled {
		return nil
	}

	bh.mu.Lock()
	defer bh.mu.Unlock()

	for _, sensorData := range packet.Data {
		// 计算数据哈希
		dataHash := calculateBlockchainDataHash(&sensorData)

		record := &BlockchainRecord{
			ID:         generateRecordID(),
			DeviceID:   sensorData.DeviceID,
			DataHash:   dataHash,
			Timestamp:  time.Now(),
			DataPacket: packet,
			Status:     "pending",
		}

		bh.pendingData = append(bh.pendingData, record)
		logger.Log.Debugf("Data recorded for blockchain: device=%s, hash=%s",
			sensorData.DeviceID, dataHash)
	}

	// 如果待处理数据达到最大块大小，打包成块
	if len(bh.pendingData) >= bh.maxBlockSize {
		return bh.packBlock()
	}

	return nil
}

// packBlock 将待处理数据打包成块
func (bh *BlockchainHandler) packBlock() error {
	if len(bh.pendingData) == 0 {
		return nil
	}

	lastBlock := bh.blocks[len(bh.blocks)-1]
	newBlock := &Block{
		Index:        lastBlock.Index + 1,
		Timestamp:    time.Now(),
		Transactions: bh.pendingData,
		PreviousHash: lastBlock.Hash,
		Nonce:        0,
	}

	// 计算块哈希
	newBlock.Hash = calculateBlockHash(newBlock)

	// 更新交易状态
	for _, tx := range newBlock.Transactions {
		tx.Status = "confirmed"
		tx.BlockHash = newBlock.Hash
	}

	bh.blocks = append(bh.blocks, newBlock)
	bh.lastBlockHash = newBlock.Hash
	bh.pendingData = make([]*BlockchainRecord, 0)

	logger.Log.Infof("Block #%d packed and confirmed: %d transactions, hash=%s",
		newBlock.Index, len(newBlock.Transactions), newBlock.Hash)

	return nil
}

// GetBlockchainStatus 获取区块链状态
func (bh *BlockchainHandler) GetBlockchainStatus() map[string]interface{} {
	bh.mu.RLock()
	defer bh.mu.RUnlock()

	return map[string]interface{}{
		"chain_id":         bh.chainID,
		"node_id":          bh.nodeID,
		"total_blocks":     len(bh.blocks),
		"pending_records":  len(bh.pendingData),
		"last_block_hash":  bh.lastBlockHash,
		"last_block_index": bh.blocks[len(bh.blocks)-1].Index,
	}
}

// GetBlock 获取指定块
func (bh *BlockchainHandler) GetBlock(index int64) *Block {
	bh.mu.RLock()
	defer bh.mu.RUnlock()

	if index >= 0 && index < int64(len(bh.blocks)) {
		return bh.blocks[index]
	}
	return nil
}

// GetPendingRecords 获取待处理记录
func (bh *BlockchainHandler) GetPendingRecords() []*BlockchainRecord {
	bh.mu.RLock()
	defer bh.mu.RUnlock()

	result := make([]*BlockchainRecord, len(bh.pendingData))
	copy(result, bh.pendingData)
	return result
}

// VerifyChain 验证区块链完整性
func (bh *BlockchainHandler) VerifyChain() bool {
	bh.mu.RLock()
	defer bh.mu.RUnlock()

	for i := 1; i < len(bh.blocks); i++ {
		currentBlock := bh.blocks[i]
		previousBlock := bh.blocks[i-1]

		// 验证哈希链接
		if currentBlock.PreviousHash != previousBlock.Hash {
			logger.Log.Warnf("Chain verification failed at block #%d", i)
			return false
		}

		// 重新计算块哈希进行验证
		recalculatedHash := calculateBlockHash(currentBlock)
		if recalculatedHash != currentBlock.Hash {
			logger.Log.Warnf("Hash mismatch at block #%d", i)
			return false
		}
	}

	logger.Log.Info("Blockchain verification passed")
	return true
}

// calculateBlockchainDataHash 计算区块链数据哈希
func calculateBlockchainDataHash(data *model.SensorData) string {
	jsonData, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// calculateBlockHash 计算块哈希
func calculateBlockHash(block *Block) string {
	blockData := struct {
		Index        int64
		Timestamp    time.Time
		PreviousHash string
		Nonce        int64
	}{
		Index:        block.Index,
		Timestamp:    block.Timestamp,
		PreviousHash: block.PreviousHash,
		Nonce:        block.Nonce,
	}

	jsonData, _ := json.Marshal(blockData)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// generateRecordID 生成记录ID
func generateRecordID() string {
	hash := sha256.Sum256([]byte(time.Now().String()))
	return "rec_" + hex.EncodeToString(hash[:8])
}
