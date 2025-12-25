package config

import (
	"os"

	"github.com/yuku-tech/go-opcua-server/internal/server"
)

// LoadConfig 加载配置
func LoadConfig() *server.ServerConfig {
	endpoint := getEnv("OPCUA_ENDPOINT", "opc.tcp://0.0.0.0:4840")
	listenPort := getEnv("OPCUA_PORT", "4840")
	listenAddr := getEnv("OPCUA_LISTEN_ADDR", "0.0.0.0:4840")
	dataPort := getEnv("DATA_PORT", "0.0.0.0:50001")

	return &server.ServerConfig{
		Endpoint:   endpoint,
		ListenPort: parsePort(listenPort),
		ListenAddr: listenAddr,
		DataPort:   dataPort,
	}
}

// getEnv 获取环境变量，有默认值
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// parsePort 解析端口号
func parsePort(portStr string) int {
	port := 4840
	if _, err := os.LookupEnv("OPCUA_PORT"); err {
		port = 4840
	}
	return port
}
