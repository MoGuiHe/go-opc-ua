# OPC UA 服务器 - 部署指南

本文档提供详细的部署和运维指南。

## 目录

1. [前置要求](#前置要求)
2. [本地部署](#本地部署)
3. [Docker部署](#docker部署)
4. [配置详解](#配置详解)
5. [监控告警](#监控告警)
6. [故障排查](#故障排查)
7. [性能优化](#性能优化)
8. [备份恢复](#备份恢复)

## 前置要求

### 最低硬件要求

- CPU: 2核及以上
- 内存: 2GB及以上
- 存储: 10GB可用空间（用于日志和数据）
- 网络: 100Mbps及以上

### 软件依赖

**方案A: 本地运行**
- Go 1.21+
- Linux/macOS/Windows (WSL2)

**方案B: Docker运行**
- Docker 20.10+
- Docker Compose 2.0+ (可选)

## 本地部署

### 步骤1: 环境准备

```bash
# 验证Go版本
go version

# 创建工作目录
mkdir -p /opt/opcua-server
cd /opt/opcua-server

# 克隆项目
git clone https://github.com/yuku-tech/go-opcua-server.git
cd go-opcua-server
```

### 步骤2: 编译

```bash
# 方法1: 使用Makefile
make build

# 方法2: 使用脚本
chmod +x build.sh
./build.sh

# 方法3: 手动编译
go mod download
CGO_ENABLED=0 go build -o bin/opcua-server cmd/main.go
```

### 步骤3: 配置环境变量

```bash
# 创建环境文件
cat > .env << EOF
OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4840
DATA_PORT=0.0.0.0:50001
LOG_LEVEL=info
EOF

# 或直接导出
export OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4840
export DATA_PORT=0.0.0.0:50001
```

### 步骤4: 启动服务

```bash
# 前台运行
./bin/opcua-server

# 后台运行 (Linux/macOS)
nohup ./bin/opcua-server > logs/server.log 2>&1 &

# 使用systemd (Linux)
sudo systemctl start opcua-server
```

### 步骤5: 验证服务

```bash
# 检查端口
netstat -an | grep -E "(4840|50001)"

# 查看日志
tail -f logs/opcua-server.log

# 测试连接
python3 test_client.py --host localhost --port 50001
```

## Docker部署

### 方案1: 单容器运行

```bash
# 构建镜像
docker build -t opcua-server:latest .

# 运行容器
docker run -d \
  --name opcua-server \
  -p 4840:4840 \
  -p 50001:50001 \
  -v $(pwd)/logs:/root/logs \
  -v $(pwd)/config:/root/config \
  -e OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4840 \
  -e DATA_PORT=0.0.0.0:50001 \
  opcua-server:latest

# 查看日志
docker logs -f opcua-server

# 停止容器
docker stop opcua-server
```

### 方案2: Docker Compose

```bash
# 启动服务
docker-compose up -d

# 查看状态
docker-compose ps

# 查看日志
docker-compose logs -f opcua-server

# 停止服务
docker-compose down

# 删除所有数据
docker-compose down -v
```

### 方案3: Kubernetes部署

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: opcua-server
spec:
  replicas: 1
  selector:
    matchLabels:
      app: opcua-server
  template:
    metadata:
      labels:
        app: opcua-server
    spec:
      containers:
      - name: opcua-server
        image: opcua-server:latest
        ports:
        - containerPort: 4840
        - containerPort: 50001
        env:
        - name: OPCUA_ENDPOINT
          value: "opc.tcp://0.0.0.0:4840"
        - name: DATA_PORT
          value: "0.0.0.0:50001"
        volumeMounts:
        - name: logs
          mountPath: /root/logs
      volumes:
      - name: logs
        emptyDir: {}
```

```bash
# 部署到Kubernetes
kubectl apply -f deployment.yaml

# 暴露服务
kubectl expose deployment opcua-server --type=LoadBalancer --port=4840
```

## 配置详解

### 环境变量

| 变量 | 说明 | 默认值 | 示例 |
|------|------|--------|------|
| `OPCUA_ENDPOINT` | OPC UA服务器端点 | `opc.tcp://0.0.0.0:4840` | `opc.tcp://192.168.1.10:4840` |
| `DATA_PORT` | 数据接收端口 | `0.0.0.0:50001` | `0.0.0.0:50001` |
| `LOG_LEVEL` | 日志级别 | `info` | `debug`, `info`, `warn`, `error` |

### 配置文件 (config/config.json)

```json
{
  "opcua": {
    "endpoint": "opc.tcp://0.0.0.0:4840",
    "listen_port": 4840,
    "max_connections": 100
  },
  "data_handler": {
    "listen_addr": "0.0.0.0:50001",
    "max_packet_size": 1048576,
    "max_connections": 100,
    "read_timeout_seconds": 300
  },
  "logging": {
    "level": "info",
    "format": "json",
    "output_file": "logs/opcua-server.log",
    "max_file_size_mb": 100,
    "max_backups": 10
  },
  "features": {
    "blockchain_enabled": true,
    "compute_center_enabled": true,
    "data_persistence_enabled": false
  }
}
```

### 端口配置

| 端口 | 协议 | 说明 | 默认 |
|------|------|------|------|
| 4840 | OPC UA | OPC UA服务器端口 | 是 |
| 50001 | TCP | 数据接收适配器层端口 | 是 |

## 监控告警

### 日志监控

```bash
# 实时监控日志
tail -f logs/opcua-server.log

# 搜索错误
grep -i error logs/opcua-server.log

# 统计日志行数
wc -l logs/opcua-server.log

# 清理旧日志
find logs -name "*.log" -mtime +30 -delete
```

### 性能监控

```bash
# 监控进程资源使用
top -p $(pgrep -f opcua-server)

# 监控网络连接
netstat -antp | grep opcua-server

# 监控内存使用
ps aux | grep opcua-server
```

### Prometheus监控集成

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'opcua-server'
    static_configs:
      - targets: ['localhost:9090']
```

### 告警规则

```yaml
# alerts.yml
groups:
  - name: opcua-server
    rules:
      - alert: OPCUAServerDown
        expr: up{job="opcua-server"} == 0
        for: 2m
        
      - alert: HighMemoryUsage
        expr: process_resident_memory_bytes{job="opcua-server"} > 500000000
        for: 5m
```

## 故障排查

### 问题1: 无法启动服务

```bash
# 检查端口占用
sudo lsof -i :4840
sudo lsof -i :50001

# 解决: 更改端口或杀死占用进程
sudo kill -9 <PID>

# 或使用不同的端口
export OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4841
export DATA_PORT=0.0.0.0:50002
```

### 问题2: 连接超时

```bash
# 检查防火墙
sudo ufw status
sudo ufw allow 4840/tcp
sudo ufw allow 50001/tcp

# Windows防火墙
netsh advfirewall firewall add rule name="OPCUA Server" dir=in action=allow protocol=tcp localport=4840

# 检查网络连通性
ping <server-ip>
telnet <server-ip> 4840
```

### 问题3: 内存泄漏

```bash
# 监控内存趋势
watch -n 1 'ps aux | grep opcua-server | grep -v grep'

# 分析内存使用
pprof http://localhost:6060/debug/pprof/heap

# 解决方案
# 1. 检查日志大小
du -sh logs/

# 2. 轮转日志
logrotate -f /etc/logrotate.d/opcua-server

# 3. 调整max_connections配置
```

### 问题4: 数据接收缓慢

```bash
# 检查网络带宽
iftop -i eth0

# 检查接收缓冲区
cat /proc/sys/net/ipv4/tcp_rmem

# 调整系统参数
sysctl -w net.ipv4.tcp_rmem="4096 87380 67108864"
sysctl -w net.core.rmem_max=67108864
```

## 性能优化

### 1. 调整连接参数

```json
{
  "data_handler": {
    "max_connections": 200,
    "read_timeout_seconds": 600
  }
}
```

### 2. 优化日志输出

```json
{
  "logging": {
    "level": "warn",
    "format": "text"
  }
}
```

### 3. 调整计算资源

```bash
# 增加计算工作线程
# 在代码中修改: computeCenter := handler.NewComputeCenter(8)
```

### 4. 操作系统优化

```bash
# Linux系统参数调优
sysctl -w net.core.somaxconn=65535
sysctl -w net.ipv4.tcp_max_syn_backlog=262144
sysctl -w net.ipv4.ip_local_port_range="10000 65000"

# 持久化配置
echo "net.core.somaxconn=65535" >> /etc/sysctl.conf
sysctl -p
```

## 备份恢复

### 备份策略

```bash
# 备份日志和配置
tar -czf backup-$(date +%Y%m%d).tar.gz \
  logs/ \
  config/ \
  data/

# 定时备份（cron）
0 2 * * * cd /opt/opcua-server && tar -czf backup-$(date +\%Y\%m\%d).tar.gz logs/ config/ data/ && mv backup-*.tar.gz /backup/
```

### 恢复流程

```bash
# 停止服务
docker-compose down
# 或
systemctl stop opcua-server

# 恢复备份
tar -xzf backup-20240101.tar.gz -C /opt/opcua-server/

# 启动服务
docker-compose up -d
# 或
systemctl start opcua-server
```

## 升级指南

### 0.1.0 → 0.2.0 (待发布)

```bash
# 1. 备份现有数据
tar -czf backup-v0.1.0.tar.gz logs/ config/ data/

# 2. 停止服务
systemctl stop opcua-server

# 3. 更新代码
git pull origin main

# 4. 重新编译
make build

# 5. 启动新版本
systemctl start opcua-server

# 6. 验证
tail -f logs/opcua-server.log
```

## 常用命令

```bash
# 构建
make build

# 运行
make run

# 测试
python3 test_client.py --mode continuous --duration 60

# 清理
make clean

# Docker构建
make docker-build

# Docker运行
make docker-run

# Docker Compose
make docker-compose-up
make docker-compose-down
```

## 获取帮助

- 查看日志: `tail -f logs/opcua-server.log`
- 测试连接: `python3 test_client.py`
- 项目文档: 见 [README.md](README.md)
- 问题报告: 提交Issue
