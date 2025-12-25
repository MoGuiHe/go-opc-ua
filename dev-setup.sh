#!/bin/bash
# 开发快速启动脚本

set -e

echo "======================================"
echo "OPC UA Server - Development Setup"
echo "======================================"

# 检查Go版本
echo "Checking Go installation..."
go version || {
    echo "Go is not installed. Please install Go 1.21+"
    exit 1
}

# 初始化项目
echo "Initializing project..."
if [ ! -f "go.sum" ]; then
    echo "  - Downloading dependencies..."
    go mod download
fi

# 创建必要目录
echo "Creating directories..."
mkdir -p bin
mkdir -p logs
mkdir -p data

# 构建
echo "Building server..."
CGO_ENABLED=0 go build -o bin/opcua-server cmd/main.go

echo ""
echo "======================================"
echo "✓ Setup completed successfully!"
echo "======================================"
echo ""
echo "To start the server, run:"
echo "  ./bin/opcua-server"
echo ""
echo "To test with sample data, run (in another terminal):"
echo "  python3 test_client.py --mode continuous --duration 30"
echo ""
