package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gopcua/opcua/server"
	"github.com/gopcua/opcua/ua"
)

// 协议类型（当前实现 OPC UA + HTTP Demo，其它协议可按同样模式扩展）
const (
	ServerProtocolOPCUA = "opcua"
	ServerProtocolHTTP  = "http"
)

func main() {
	protocol := flag.String("protocol", ServerProtocolOPCUA, "协议类型: opcua / http / ...")
	port := flag.Int("port", 4840, "服务器端口")
	flag.Parse()

	switch strings.ToLower(*protocol) {
	case ServerProtocolOPCUA:
		runOPCUAServer(*port)
	case ServerProtocolHTTP:
		runHTTPServer(*port)
	default:
		log.Fatalf("暂不支持的协议类型: %s", *protocol)
	}
}

// ================= OPC UA 服务器实现 =================

func runOPCUAServer(port int) {
	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建服务器
	srv := server.New(
		server.EndPoint("0.0.0.0", port),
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
		log.Fatalf("OPC UA 服务器启动失败: %v", err)
	}

	log.Println("===========================================")
	log.Println("OPC UA 服务器已启动")
	log.Printf("端点: opc.tcp://0.0.0.0:%d", port)
	log.Println("===========================================")
	log.Println("可用节点:")
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Int32", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Float64", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.String", nsIdx)
	log.Printf("  - ns=%d;s=Demo.Static.Scalar.Boolean", nsIdx)
	log.Println("===========================================")
	log.Printf("测试客户端命令:")
	log.Printf("  go run opcua_client.go -protocol opcua -endpoint opc.tcp://127.0.0.1:%d -address ns=%d;s=Demo.Static.Scalar.Int32 -value 123", port, nsIdx)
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

	log.Println("\n正在关闭 OPC UA 服务器...")
	cancel()
	srv.Close()
	log.Println("OPC UA 服务器已关闭")
}

// ================= HTTP Demo 服务器实现 =================

// runHTTPServer：简单演示型服务，用于接收客户端通过 HTTP 发送的 WriteCommand JSON
// 仅为演示“协议适配框架”，真实项目中应替换成对应行业协议栈/网关。
func runHTTPServer(port int) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("HTTP Demo Server: 使用 POST /write 接收写入命令\n"))
	})

	mux.HandleFunc("/write", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte("只支持 POST"))
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("读取请求体失败"))
			return
		}
		defer r.Body.Close()

		log.Printf("[HTTP] 收到写入请求: %s", string(body))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf("0.0.0.0:%d", port)

	log.Println("===========================================")
	log.Println("HTTP Demo 服务器已启动")
	log.Printf("监听地址: http://%s", addr)
	log.Println("===========================================")
	log.Println("示例客户端:")
	log.Printf("  go run opcua_client.go -protocol http -endpoint http://127.0.0.1:%d -address write -value 123", port)
	log.Println("===========================================")
	log.Println("按 Ctrl+C 停止服务器")

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// 处理退出信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务器启动失败: %v", err)
		}
	}()

	<-sigCh

	log.Println("\n正在关闭 HTTP 服务器...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("HTTP 服务器已关闭")
}
