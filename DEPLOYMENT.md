# 部署和生产运行指南

## 1. 快速开始

### 1.1 开发环境部署

```bash
# 1. 进入项目目录
cd python-opcua-server

# 2. 安装依赖
pip install -r requirements.txt

# 3. 运行服务器
python server.py
```

### 1.2 使用快速启动脚本

```bash
python quickstart.py
```

## 2. 生产环境部署

### 2.1 Linux系统部署 (推荐)

#### 前置要求
- Python 3.7+
- systemd (Ubuntu 16.04+, CentOS 7+)

#### 步骤

**1. 创建服务用户**
```bash
sudo useradd -r -s /bin/bash opcua
```

**2. 创建应用目录**
```bash
sudo mkdir -p /opt/opcua-server
sudo chown opcua:opcua /opt/opcua-server
```

**3. 复制文件**
```bash
sudo cp -r /path/to/python-opcua-server/* /opt/opcua-server/
sudo chown -R opcua:opcua /opt/opcua-server
```

**4. 安装依赖**
```bash
cd /opt/opcua-server
sudo -u opcua pip install -r requirements.txt --user
```

**5. 创建systemd服务文件**
```bash
sudo nano /etc/systemd/system/opcua-server.service
```

添加以下内容:
```ini
[Unit]
Description=Python OPC UA Server
After=network.target

[Service]
Type=simple
User=opcua
WorkingDirectory=/opt/opcua-server
ExecStart=/usr/bin/python3 /opt/opcua-server/server.py
Restart=on-failure
RestartSec=10
StandardOutput=append:/var/log/opcua-server/server.log
StandardError=append:/var/log/opcua-server/server.log

[Install]
WantedBy=multi-user.target
```

**6. 创建日志目录**
```bash
sudo mkdir -p /var/log/opcua-server
sudo chown opcua:opcua /var/log/opcua-server
```

**7. 启用和启动服务**
```bash
sudo systemctl daemon-reload
sudo systemctl enable opcua-server
sudo systemctl start opcua-server
```

**8. 验证服务**
```bash
sudo systemctl status opcua-server
sudo journalctl -u opcua-server -f  # 查看实时日志
```

### 2.2 Windows系统部署

#### 方法1: 使用NSSM (Non-Sucking Service Manager)

**1. 下载NSSM**
从 https://nssm.cc/download 下载

**2. 安装为服务**
```cmd
nssm install OPCUAServer "C:\Python\python.exe" "C:\path\to\server.py"
nssm set OPCUAServer AppDirectory "C:\path\to\python-opcua-server"
nssm set OPCUAServer AppStdout "C:\logs\opcua-server.log"
nssm set OPCUAServer AppStderr "C:\logs\opcua-server.log"
nssm start OPCUAServer
```

**3. 管理服务**
```cmd
nssm status OPCUAServer      # 查看状态
nssm stop OPCUAServer        # 停止服务
nssm start OPCUAServer       # 启动服务
nssm remove OPCUAServer      # 移除服务
```

#### 方法2: 使用任务计划程序

1. 打开任务计划程序
2. 创建基本任务
3. 设置触发器为"计算机启动时"
4. 操作设置为运行 `python server.py`
5. 设置"如果任务失败，重新启动"

### 2.3 Docker部署

**创建 Dockerfile**
```dockerfile
FROM python:3.9-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install -r requirements.txt

COPY . .

EXPOSE 4840 50001-50099

CMD ["python", "server.py"]
```

**构建镜像**
```bash
docker build -t opcua-server .
```

**运行容器**
```bash
docker run -d \
  --name opcua-server \
  -p 4840:4840 \
  -p 50001-50099:50001-50099 \
  -v /data/opcua:/app/data \
  -v /logs/opcua:/app/logs \
  opcua-server
```

**Docker Compose**
```yaml
version: '3.8'
services:
  opcua-server:
    build: .
    container_name: opcua-server
    ports:
      - "4840:4840"
      - "50001-50099:50001-50099"
    volumes:
      - ./data:/app/data
      - ./logs:/app/logs
    restart: unless-stopped
    environment:
      - PYTHONUNBUFFERED=1
```

## 3. 配置管理

### 3.1 自定义配置

编辑 `config.json`:

```json
{
  "OPCUA_ENDPOINT": "opc.tcp://0.0.0.0:4840/freeopcua/server/",
  "OPCUA_SERVER_NAME": "My Factory Server",
  "TCP_PORT_RANGE": [50001, 50100],
  "TCP_TIMEOUT": 30,
  "LOG_LEVEL": "INFO",
  "ENABLE_DATA_PERSISTENCE": true,
  "TEMP_WARNING_HIGH": 80.0,
  "TEMP_WARNING_LOW": 0.0,
  "PRESSURE_WARNING_HIGH": 2000.0,
  "PRESSURE_WARNING_LOW": 800.0
}
```

### 3.2 环境变量配置

在systemd服务文件中添加:
```ini
Environment="LOG_LEVEL=DEBUG"
Environment="DB_FILE=/var/lib/opcua/factory_data.db"
```

## 4. 监控和维护

### 4.1 定期备份

创建备份脚本 `backup.sh`:
```bash
#!/bin/bash
BACKUP_DIR="/backup/opcua-$(date +%Y%m%d_%H%M%S)"
mkdir -p $BACKUP_DIR
cp /opt/opcua-server/factory_data.db $BACKUP_DIR/
cp /var/log/opcua-server/server.log $BACKUP_DIR/
tar -czf "$BACKUP_DIR.tar.gz" "$BACKUP_DIR"
rm -rf "$BACKUP_DIR"
```

使用crontab定期执行:
```bash
# 每天凌晨2点备份
0 2 * * * /opt/opcua-server/backup.sh
```

### 4.2 日志轮换

创建 `/etc/logrotate.d/opcua-server`:
```
/var/log/opcua-server/server.log {
    daily
    rotate 30
    compress
    delaycompress
    notifempty
    create 0640 opcua opcua
    sharedscripts
    postrotate
        systemctl reload opcua-server > /dev/null 2>&1 || true
    endscript
}
```

### 4.3 性能监控

**使用系统工具监控**
```bash
# 查看进程
ps aux | grep server.py

# 查看端口占用
netstat -tuln | grep 50001

# 查看CPU和内存
top -p $(pgrep -f server.py)

# 查看磁盘使用
du -sh /opt/opcua-server/
```

### 4.4 日志分析

**查看实时日志**
```bash
tail -f /var/log/opcua-server/server.log
```

**查看错误**
```bash
grep ERROR /var/log/opcua-server/server.log | tail -20
```

**查看告警**
```bash
grep ALERT /var/log/opcua-server/server.log | tail -20
```

## 5. 故障排查

### 5.1 服务无法启动

**检查日志**
```bash
journalctl -u opcua-server -n 50
```

**常见原因**
- 端口被占用: `lsof -i :4840`
- Python路径错误: 确认Python安装位置
- 权限问题: 检查文件权限

### 5.2 连接问题

**测试TCP连接**
```bash
telnet localhost 50001
```

**查看监听端口**
```bash
netstat -tuln | grep LISTEN
```

### 5.3 数据未保存

**检查数据库权限**
```bash
ls -la /opt/opcua-server/factory_data.db
```

**检查磁盘空间**
```bash
df -h
```

## 6. 性能优化

### 6.1 调整缓冲区大小

在 `config.json` 中:
```json
{
  "TCP_BUFFER_SIZE": 4096,
  "TCP_TIMEOUT": 60
}
```

### 6.2 增加并发连接

修改系统限制:
```bash
# 编辑 /etc/security/limits.conf
opcua soft nofile 65536
opcua hard nofile 65536
```

### 6.3 数据库优化

定期清理旧数据:
```bash
python maintenance.py  # 选择选项5
```

## 7. 安全加固

### 7.1 防火墙配置

**Linux (UFW)**
```bash
sudo ufw allow 4840/tcp
sudo ufw allow 50001:50099/tcp
```

**Linux (iptables)**
```bash
sudo iptables -A INPUT -p tcp --dport 4840 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 50001:50099 -j ACCEPT
```

### 7.2 OPC UA安全

启用OPC UA认证 (需修改server.py):
```python
# 添加安全策略
from opcua import ua
endpoint_url = "opc.tcp://0.0.0.0:4840/freeopcua/server/"
server.set_security_policy([
    ua.SecurityPolicyType.Basic256Sha256
])
```

### 7.3 数据加密

使用SSL/TLS加密TCP连接:
```python
# 修改TCP服务器启动代码
ssl_context = ssl.create_default_context(ssl.Purpose.CLIENT_AUTH)
ssl_context.load_cert_chain('cert.pem', 'key.pem')
```

## 8. 运行检查清单

部署前检查:
- [ ] Python 3.7+ 已安装
- [ ] 所有依赖已安装
- [ ] 端口未被占用
- [ ] 磁盘空间充足 (至少1GB)
- [ ] 文件权限正确
- [ ] 备份策略已制定
- [ ] 监控告警已配置
- [ ] 防火墙规则已配置
- [ ] 日志轮换已配置

生产环境检查:
- [ ] 服务正常运行
- [ ] 日志正常输出
- [ ] 连接正常建立
- [ ] 数据正常保存
- [ ] 告警正常触发
- [ ] 备份正常执行
- [ ] 性能指标正常

## 9. 升级和回滚

### 9.1 升级步骤

```bash
# 1. 备份数据
cp factory_data.db factory_data.db.backup

# 2. 停止服务
sudo systemctl stop opcua-server

# 3. 更新代码
git pull origin main
# 或者手动复制新文件

# 4. 安装新依赖
pip install -r requirements.txt

# 5. 启动服务
sudo systemctl start opcua-server

# 6. 验证
sudo systemctl status opcua-server
```

### 9.2 回滚步骤

```bash
# 1. 停止服务
sudo systemctl stop opcua-server

# 2. 恢复备份
cp factory_data.db.backup factory_data.db

# 3. 恢复代码
git checkout <previous-version>

# 4. 启动服务
sudo systemctl start opcua-server
```

## 10. 支持和反馈

如有问题:
1. 查看 README.md
2. 查看 ARCHITECTURE.md
3. 查看日志文件
4. 运行 maintenance.py 检查系统状态
