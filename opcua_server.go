package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gopcua/opcua/server"
	"github.com/gopcua/opcua/ua"
)

func main() {
	port := flag.Int("port", 4840, "OPC UA 服务器端口")
	flag.Parse()

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建服务器
	srv := server.New(
		server.EndPoint("0.0.0.0", *port),
	)

	// 创建自定义命名空间
	ns := server.NewNodeNameSpace(srv, "http://github.com/cosmos-link/go-opc-ua")
	nsIdx := srv.AddNamespace(ns)

	// 创建变量节点
	int32Node := server.NewVariableNode(
		ua.NewStringNodeID(uint16(nsIdx), "Demo.Static.Scalar.Int32"),
		"Demo.Static.Scalar.Int32",
		int32(0),
	)
	ns.AddNode(int32Node)

	float64Node := server.NewVariableNode(
		ua.NewStringNodeID(uint16(nsIdx), "Demo.Static.Scalar.Float64"),
		"Demo.Static.Scalar.Float64",
		float64(0.0),
	)
	ns.AddNode(float64Node)

	stringNode := server.NewVariableNode(
		ua.NewStringNodeID(uint16(nsIdx), "Demo.Static.Scalar.String"),
		"Demo.Static.Scalar.String",
		"",
	)
	ns.AddNode(stringNode)

	boolNode := server.NewVariableNode(
		ua.NewStringNodeID(uint16(nsIdx), "Demo.Static.Scalar.Boolean"),
		"Demo.Static.Scalar.Boolean",
		false,
	)
	ns.AddNode(boolNode)

	// 启动服务器
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}

	log.Println("===========================================")
	log.Println("OPC UA 服务器已启动")
	log.Printf("端点: opc.tcp://0.0.0.0:%d", *port)
	log.Println("===========================================")
	log.Println("可用节点:")
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Int32", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Float64", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.String", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Boolean", nsIdx)
	log.Println("===========================================")
	log.Printf("测试客户端命令:")
	log.Printf("  go run opcua_client.go -endpoint opc.tcp://127.0.0.1:%d -node ns=%d;s=Demo.Static.Scalar.Int32 -value 123", *port, nsIdx)
	log.Println("===========================================")
	log.Println("按 Ctrl+C 停止服务器")

	// 监听外部写入通知
	go func() {
		for key := range ns.ExternalNotification {
			log.Printf("[通知] 节点 %s 被客户端修改", key)
		}
	}()

	// 定期读取并显示节点值
	valueCache := make(map[string]interface{})
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		nodeKeys := []string{
			"Demo.Static.Scalar.Int32",
			"Demo.Static.Scalar.Float64",
			"Demo.Static.Scalar.String",
			"Demo.Static.Scalar.Boolean",
		}
		for range ticker.C {
			log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
			log.Println("【当前节点值】")
			for _, key := range nodeKeys {
				node := ns.Node(ua.NewStringNodeID(uint16(nsIdx), key))
				if node != nil {
					attr, err := node.Attribute(ua.AttributeIDValue)
					if err == nil && attr != nil && attr.Value != nil {
						dv := attr.Value
						var actualValue interface{}

						if dv.Value != nil {
							actualValue = dv.Value.Value()
						} else {
							actualValue = "<nil>"
						}

						valueCache[key] = actualValue
						log.Printf("  %-35s = %v (类型: %T)", key, actualValue, actualValue)
					} else {
						log.Printf("  %-35s = %v (缓存)", key, valueCache[key])
					}
				}
			}
			log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		}
	}()

	// 处理退出信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("\n正在关闭服务器...")
	cancel()
	srv.Close()
	log.Println("服务器已关闭")
}
