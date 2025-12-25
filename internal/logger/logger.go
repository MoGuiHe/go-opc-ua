package logger

import (
	"io"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func init() {
	Log = logrus.New()
	Log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		PrettyPrint:     true,
	})

	// 始终输出到 stdout
	Log.SetOutput(os.Stdout)

	// 尝试同时输出到文件（如果可能）
	logDir := "logs"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		os.MkdirAll(logDir, 0755)
	}

	// 如果文件创建失败，继续使用 stdout
	logFile := filepath.Join(logDir, "opcua-server.log")
	if file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666); err == nil {
		// 使用 multi-writer 同时输出到 stdout 和文件
		Log.SetOutput(io.MultiWriter(os.Stdout, file))
	}

	// 开发环境设置日志级别
	Log.SetLevel(logrus.InfoLevel)
}

// GetLogger 返回全局logger实例
func GetLogger() *logrus.Logger {
	return Log
}
