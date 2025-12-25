# 🚀 开始使用 OPC UA 服务器

## ⚡ 3 分钟快速启动

### 选项 1: Docker (推荐) ✨

```bash
cd go-opcua-server
docker-compose up -d
```

✅ 完成！服务已启动

```bash
# 验证
docker-compose logs opcua-server
```

### 选项 2: 本地运行

```bash
./build.sh
./bin/opcua-server
```

### 选项 3: 查看更多

📖 详细指南: [QUICKSTART.md](QUICKSTART.md)

---

## 🧪 测试服务

```bash
# 发送测试数据
python3 test_client.py
```

输出应该显示：
```
✓ Sent packet pkt_001_... (XXX bytes)
✓ Received ACK: 000002 0001
```

---

## 📊 访问数据

### OPC UA 客户端连接

1. 下载 UaExpert
2. 新建连接: `opc.tcp://localhost:4840`
3. 点击连接
4. 浏览节点树

### 查看日志

```bash
tail -f logs/opcua-server.log
```

---

## 📚 完整文档

| 文档 | 说明 |
|------|------|
| [INDEX.md](INDEX.md) | 📚 文档导航 (从这里开始) |
| [QUICKSTART.md](QUICKSTART.md) | 🚀 详细快速开始 |
| [README.md](README.md) | 📖 完整项目说明 |
| [API.md](API.md) | 🔌 API 接口规范 |
| [DEPLOYMENT.md](DEPLOYMENT.md) | 🔧 部署运维指南 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 🏗️ 系统架构设计 |

---

## 🎯 常见任务

### 我想...

- 🚀 **快速启动** → [QUICKSTART.md](QUICKSTART.md)
- 📊 **连接 OPC UA** → [API.md](API.md#使用opc-ua客户端连接)
- 📤 **发送数据** → [API.md](API.md#发送数据)
- 🐳 **使用 Docker** → [DEPLOYMENT.md](DEPLOYMENT.md#docker部署)
- 🔍 **理解架构** → [ARCHITECTURE.md](ARCHITECTURE.md)
- 🛠️ **部署到生产** → [DEPLOYMENT.md](DEPLOYMENT.md)
- 🐛 **解决问题** → [DEPLOYMENT.md](DEPLOYMENT.md#故障排查)

---

## 📞 需要帮助？

1. 📖 查看 [INDEX.md](INDEX.md) 找到相关文档
2. 🔍 查看日志: `tail -f logs/opcua-server.log`
3. 🧪 运行测试: `python3 test_client.py`
4. 📚 阅读相关文档

---

## ✨ 项目特色

```
✅ 完整的 OPC UA 服务器
✅ 支持 TCP 数据接收 (端口 50001)
✅ 数据采集和分析
✅ 区块链数据存证
✅ 分布式算力中心
✅ 生产级代码质量
✅ Docker 容器化
✅ 完整文档和示例
```

---

## 🎉 现在开始!

```bash
# 选择一个命令
docker-compose up -d              # 推荐: Docker Compose
# 或
./build.sh && ./run.sh           # 本地运行
```

然后阅读 [QUICKSTART.md](QUICKSTART.md) 了解详情。

---

**点击 [INDEX.md](INDEX.md) 查看完整的文档导航** 📚
