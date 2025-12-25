#!/bin/bash

# 构建脚本
set -e

echo "Building OPC UA Server..."

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# 下载依赖
echo "Downloading dependencies..."
go mod download

# 编译
echo "Compiling..."
mkdir -p bin
CGO_ENABLED=0 go build -v -o bin/opcua-server cmd/main.go

echo "Build completed successfully!"
echo "Binary location: ./bin/opcua-server"

# 创建必要的目录
mkdir -p logs
mkdir -p data

echo "Ready to run: ./bin/opcua-server"
