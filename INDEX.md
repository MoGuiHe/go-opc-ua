# 📚 OPC UA 服务器 - 文档索引与导航

欢迎使用宇酷通 OPC UA 服务器！

本页面帮助您快速找到所需的文档和资源。

---

## 🚀 快速开始（选择您的场景）

### 我是新用户，想立即开始
👉 **阅读 5 分钟**: [QUICKSTART.md](QUICKSTART.md)

步骤：
1. 安装 Docker (可选)
2. 运行 `docker-compose up -d`
3. 运行 `python3 test_client.py`
4. ✅ 完成！

---

## 📖 文档导航

### 按用户角色分类

#### 👨‍💼 **项目管理人员**
- [COMPLETION_REPORT.md](COMPLETION_REPORT.md) - 项目完成报告
- [DELIVERY.md](DELIVERY.md) - 项目交付文档
- [MANIFEST.md](MANIFEST.md) - 文件清单

#### 👨‍💻 **开发人员**
- [README.md](README.md) - 项目总体说明
- [ARCHITECTURE.md](ARCHITECTURE.md) - 系统架构设计
- [API.md](API.md) - API 接口规范
- [internal/](internal/) - 源代码目录

#### 🔧 **运维工程师**
- [DEPLOYMENT.md](DEPLOYMENT.md) - 部署和运维指南
- [Dockerfile](Dockerfile) - Docker 镜像定义
- [opcua-server.service](opcua-server.service) - Systemd 服务
- [opcua-server.logrotate](opcua-server.logrotate) - 日志轮转

#### 🎓 **学习者**
- [QUICKSTART.md](QUICKSTART.md) - 快速开始
- [README.md](README.md) - 功能介绍
- [API.md](API.md) - 代码示例

---

## 📚 文档详解

### 按内容类型分类

#### 📋 **概览文档** (读这些来理解项目)

| 文档 | 内容 | 阅读时间 |
|------|------|---------|
| [README.md](README.md) | 项目功能、架构、使用示例 | 20 分钟 |
| [QUICKSTART.md](QUICKSTART.md) | 快速安装和运行 | 5 分钟 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 系统设计和架构 | 30 分钟 |

#### 🔧 **技术文档** (读这些来实现功能)

| 文档 | 内容 | 适用于 |
|------|------|--------|
| [API.md](API.md) | API 规范和代码示例 | 开发人员 |
| [DEPLOYMENT.md](DEPLOYMENT.md) | 部署、配置、监控 | 运维人员 |
| [cmd/main.go](cmd/main.go) | 源代码（主程序） | 开发者 |
| [internal/](internal/) | 源代码（核心模块） | 开发者 |

#### 📊 **报告文档** (读这些来了解交付情况)

| 文档 | 内容 |
|------|------|
| [COMPLETION_REPORT.md](COMPLETION_REPORT.md) | 项目完成状态 |
| [DELIVERY.md](DELIVERY.md) | 项目交付清单 |
| [MANIFEST.md](MANIFEST.md) | 文件清单 |

---

## 🎯 按任务查找文档

### "我想启动服务器"

1. **最快方式（3 步）**
   ```bash
   docker-compose up -d
   python3 test_client.py
   docker-compose logs
   ```
   📖 参考: [QUICKSTART.md](QUICKSTART.md)

2. **本地运行方式**
   ```bash
   ./build.sh
   ./bin/opcua-server
   ```
   📖 参考: [README.md](README.md) 快速开始部分

### "我想连接 OPC UA 服务器"

📖 参考: [API.md](API.md) 中的 "使用 OPC UA 客户端连接"

示例：
- 使用 UaExpert: `opc.tcp://localhost:4840`
- 使用 Python: 见 API.md 代码示例

### "我想发送数据到服务器"

📖 参考: [API.md](API.md) 中的 "发送数据"

支持的语言：
- Python: [test_client.py](test_client.py)
- Go: [README.md](README.md) 中的示例
- JavaScript: [API.md](API.md) 中的示例

### "我想部署到生产环境"

📖 参考: [DEPLOYMENT.md](DEPLOYMENT.md)

部署选项：
- Docker: 见 [docker-compose.yml](docker-compose.yml)
- Systemd: 见 [opcua-server.service](opcua-server.service)
- Kubernetes: 见 DEPLOYMENT.md

### "我想扩展或修改代码"

1. 理解架构: [ARCHITECTURE.md](ARCHITECTURE.md)
2. 查看源代码: [internal/](internal/)
3. 学习现有模块: 见各 .go 文件的注释

### "我遇到问题"

1. 查看日志: `tail -f logs/opcua-server.log`
2. 查看故障排查: [DEPLOYMENT.md](DEPLOYMENT.md) 故障排查部分
3. 运行测试: `python3 test_client.py`

---

## 💻 代码导航

### 源代码结构

```
cmd/
  main.go                    ← 程序入口，协调各模块

internal/
  logger/
    logger.go               ← 日志系统
  
  server/
    opcua_server.go         ← OPC UA 服务器核心
  
  handler/
    data_handler.go         ← TCP 数据接收处理
    data_collector.go       ← 数据采集器
    blockchain_handler.go   ← 区块链模块
    compute_center.go       ← 算力中心
  
  model/
    data.go                 ← 数据模型定义

config/
  config.go                 ← 配置加载器
  config.json               ← 配置示例
```

### 功能对应

| 需求 | 实现位置 |
|------|---------|
| 启动 OPC UA 服务器 | `internal/server/opcua_server.go` |
| 接收 TCP 数据 | `internal/handler/data_handler.go` |
| 采集传感器数据 | `internal/handler/data_collector.go` |
| 区块链存证 | `internal/handler/blockchain_handler.go` |
| 分布式计算 | `internal/handler/compute_center.go` |
| 日志记录 | `internal/logger/logger.go` |

---

## 🛠️ 工具和脚本

### 快速命令

```bash
# 构建
make build
./build.sh

# 运行
make run
./run.sh

# 测试
python3 test_client.py --mode continuous

# Docker
docker-compose up -d
docker-compose logs -f

# 清理
make clean
./clean.sh
```

📖 参考: [Makefile](Makefile)

---

## 🔍 关键信息速查

### 端口号
- **OPC UA**: 4840
- **TCP 数据接收**: 50001

### 环境变量
```bash
OPCUA_ENDPOINT=opc.tcp://0.0.0.0:4840
DATA_PORT=0.0.0.0:50001
LOG_LEVEL=info
```

### 配置文件
- `config/config.json` - 服务器配置
- `docker-compose.yml` - Docker 配置
- `Dockerfile` - 容器镜像

### 日志位置
- `logs/opcua-server.log` - 服务器日志

### 数据格式
参考 [API.md](API.md) 中的"数据接收接口"部分

---

## 📞 获取帮助

### 问题排查流程

1. **查看日志**
   ```bash
   tail -f logs/opcua-server.log
   ```
   📖 参考: [DEPLOYMENT.md](DEPLOYMENT.md) 监控部分

2. **检查配置**
   ```bash
   cat config/config.json
   ```

3. **运行测试**
   ```bash
   python3 test_client.py
   ```

4. **查看文档**
   - [DEPLOYMENT.md](DEPLOYMENT.md) - 故障排查部分
   - [API.md](API.md) - 错误处理部分
   - [README.md](README.md) - FAQ 部分

---

## 📈 更新和升级

### 查看最新更改
- [COMPLETION_REPORT.md](COMPLETION_REPORT.md) - 完成情况

### 升级指南
- [DEPLOYMENT.md](DEPLOYMENT.md) 中的升级部分

---

## 🎓 学习路径

### 初学者路径（1-2 小时）
1. 读 [QUICKSTART.md](QUICKSTART.md) (5 分钟)
2. 运行 Docker Compose (2 分钟)
3. 运行测试客户端 (3 分钟)
4. 查看日志 (5 分钟)
5. 读 [README.md](README.md) (20 分钟)

### 开发人员路径（4-6 小时）
1. 学完初学者路径
2. 读 [ARCHITECTURE.md](ARCHITECTURE.md) (30 分钟)
3. 读 [API.md](API.md) (30 分钟)
4. 研究源代码 (2 小时)
5. 修改并运行代码 (1-2 小时)

### 运维人员路径（2-3 小时）
1. 学完初学者路径
2. 读 [DEPLOYMENT.md](DEPLOYMENT.md) (45 分钟)
3. 学习 Docker: `docker-compose up/down` (30 分钟)
4. 学习 Systemd: systemctl 命令 (30 分钟)
5. 练习监控和告警 (30 分钟)

---

## ✅ 检查清单

### 首次使用检查

- [ ] 已下载项目代码
- [ ] 已安装 Docker (或 Go)
- [ ] 已运行 `docker-compose up -d`
- [ ] 已验证服务启动 (检查日志)
- [ ] 已测试数据接收 (运行 test_client.py)
- [ ] 已查看 logs/opcua-server.log
- [ ] 已连接 OPC UA 客户端
- [ ] 已阅读 QUICKSTART.md

### 部署前检查

- [ ] 已阅读 DEPLOYMENT.md
- [ ] 已配置环境变量
- [ ] 已检查端口可用性
- [ ] 已配置防火墙
- [ ] 已准备日志轮转
- [ ] 已设置备份计划
- [ ] 已准备监控告警
- [ ] 已进行压力测试

---

## 📚 相关资源

### OPC UA 标准
- OPC Foundation: https://opcfoundation.org
- OPC UA 规范: https://reference.opcfoundation.org

### Go 相关
- go-opcua 库: https://github.com/gopcua/opcua
- Go 官方网站: https://go.dev

### Docker
- Docker 官方: https://docker.com
- Docker 文档: https://docs.docker.com

---

## 🎯 快速链接

**最常用的 5 个文档:**

1. 📖 [QUICKSTART.md](QUICKSTART.md) - 立即开始
2. 📖 [README.md](README.md) - 功能介绍
3. 📖 [API.md](API.md) - 接口规范
4. 🔧 [DEPLOYMENT.md](DEPLOYMENT.md) - 部署指南
5. 🏗️ [ARCHITECTURE.md](ARCHITECTURE.md) - 架构设计

---

## 💬 反馈和贡献

如有任何问题或建议：

1. 查看已有文档
2. 检查日志获取错误信息
3. 提交 Issue (如适用)
4. 提交 PR (如要改进)

---

**祝您使用愉快！** 🎉

有任何问题，请返回此页面查找相关文档。
