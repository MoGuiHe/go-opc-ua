#!/bin/bash

# 运行脚本
set -e

if [ ! -f "bin/opcua-server" ]; then
    echo "Binary not found. Run './build.sh' first."
    exit 1
fi

# 设置环境变量
export OPCUA_ENDPOINT="opc.tcp://0.0.0.0:4840"
export DATA_PORT="0.0.0.0:50001"
export LOG_LEVEL="info"

# 运行
./bin/opcua-server
