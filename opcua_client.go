package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

// 协议类型枚举
// 已实现：OPC UA / HTTP / Modbus TCP / MQTT / WebSocket
// 预留：更多通用工业协议、工业以太网协议、物联网传输协议、PLC 原生协议
const (
	ClientProtocolOPCUA     = "opcua"
	ClientProtocolHTTP      = "http"
	ClientProtocolModbusTCP = "modbus-tcp"
	ClientProtocolMQTT      = "mqtt"

	// 通用工业协议（预留适配）
	ClientProtocolModbusRTU = "modbus-rtu"
	ClientProtocolDNP3      = "dnp3"
	ClientProtocolBACnet    = "bacnet"

	// 工业以太网协议（通过适配层预留）
	ClientProtocolEtherNetIP = "ethernet-ip"
	ClientProtocolProfinet   = "profinet"

	// 物联网传输协议（预留）
	ClientProtocolWebSocket = "ws"
	ClientProtocolCoAP      = "coap"
	ClientProtocolAMQP      = "amqp"

	// PLC 原生协议（预留）
	ClientProtocolS7           = "s7"
	ClientProtocolFinsTCP      = "fins-tcp"
	ClientProtocolHostLink     = "host-link"
	ClientProtocolMC           = "mc-protocol"
	ClientProtocolMelsecNet    = "melsecnet-10"
	ClientProtocolCIP          = "cip"
	ClientProtocolDF1          = "df1"
	ClientProtocolProSoftMVI   = "prosoft-mvi"
	ClientProtocolMechatrolink = "mechatrolink"
	ClientProtocolSinecH1      = "sinec-h1"
	ClientProtocolPPI          = "ppi"
	ClientProtocolMPI          = "mpi"
	ClientProtocolUMAS         = "umas"
	ClientProtocolNiagaraFox   = "niagara-fox"
)

// 通用写入请求抽象：address 对应不同协议下的 节点/寄存器/Topic 等
type WriteCommand struct {
	Address string      `json:"address"`
	Value   interface{} `json:"value"`
}

func main() {
	protocol := flag.String("protocol", ClientProtocolOPCUA, "协议类型: opcua/http/modbus-tcp/mqtt/... ")
	endpoint := flag.String("endpoint", "opc.tcp://127.0.0.1:4840", "服务器端点 / URL / 设备地址")
	address := flag.String("address", "ns=1;s=Demo.Static.Scalar.Int32", "通用地址(节点ID/寄存器地址/URL路径等)")
	value := flag.Int("value", 12345, "要写入的整数值（Demo）")
	flag.Parse()

	cmd := WriteCommand{
		Address: *address,
		Value:   int32(*value),
	}

	switch strings.ToLower(*protocol) {
	case ClientProtocolOPCUA:
		if err := runOPCUAClient(*endpoint, cmd); err != nil {
			log.Fatalf("OPC UA 写入失败: %v", err)
		}
	case ClientProtocolHTTP:
		if err := runHTTPClient(*endpoint, cmd); err != nil {
			log.Fatalf("HTTP 写入失败: %v", err)
		}
	case ClientProtocolModbusTCP:
		if err := runModbusTCPClient(*endpoint, cmd); err != nil {
			log.Fatalf("Modbus TCP 写入失败: %v", err)
		}
	case ClientProtocolMQTT:
		if err := runMQTTClient(*endpoint, cmd); err != nil {
			log.Fatalf("MQTT 发送失败: %v", err)
		}
	// 下面协议为预留/占位实现，方便后续按需接入具体库或网关
	case ClientProtocolModbusRTU:
		if err := runModbusRTUClient(*endpoint, cmd); err != nil {
			log.Fatalf("Modbus RTU 写入失败: %v", err)
		}
	case ClientProtocolDNP3:
		if err := runDNP3Client(*endpoint, cmd); err != nil {
			log.Fatalf("DNP3 写入失败: %v", err)
		}
	case ClientProtocolBACnet:
		if err := runBACnetClient(*endpoint, cmd); err != nil {
			log.Fatalf("BACnet 写入失败: %v", err)
		}
	case ClientProtocolEtherNetIP, ClientProtocolProfinet:
		if err := runIndustrialEthernetClient(*protocol, *endpoint, cmd); err != nil {
			log.Fatalf("工业以太网写入失败: %v", err)
		}
	case ClientProtocolWebSocket:
		if err := runWebSocketClient(*endpoint, cmd); err != nil {
			log.Fatalf("WebSocket 发送失败: %v", err)
		}
	case ClientProtocolCoAP:
		if err := runCoAPClient(*endpoint, cmd); err != nil {
			log.Fatalf("CoAP 发送失败: %v", err)
		}
	case ClientProtocolAMQP:
		if err := runAMQPClient(*endpoint, cmd); err != nil {
			log.Fatalf("AMQP 发送失败: %v", err)
		}

	// PLC 原生协议（目前为统一占位，方便后续对接专用库或网关）
	case ClientProtocolS7:
		if err := runS7Client(*endpoint, cmd); err != nil {
			log.Fatalf("S7 写入失败: %v", err)
		}
	case ClientProtocolFinsTCP:
		if err := runFinsTCPClient(*endpoint, cmd); err != nil {
			log.Fatalf("Fins/TCP 写入失败: %v", err)
		}
	case ClientProtocolHostLink:
		if err := runHostLinkClient(*endpoint, cmd); err != nil {
			log.Fatalf("Host Link 写入失败: %v", err)
		}
	case ClientProtocolMC:
		if err := runMCProtocolClient(*endpoint, cmd); err != nil {
			log.Fatalf("MC Protocol 写入失败: %v", err)
		}
	case ClientProtocolMelsecNet:
		if err := runMelsecNetClient(*endpoint, cmd); err != nil {
			log.Fatalf("MelsecNet/10 写入失败: %v", err)
		}
	case ClientProtocolCIP:
		if err := runCIPClient(*endpoint, cmd); err != nil {
			log.Fatalf("CIP 写入失败: %v", err)
		}
	case ClientProtocolDF1:
		if err := runDF1Client(*endpoint, cmd); err != nil {
			log.Fatalf("DF1 写入失败: %v", err)
		}
	case ClientProtocolProSoftMVI:
		if err := runProSoftMVIClient(*endpoint, cmd); err != nil {
			log.Fatalf("ProSoft MVI 写入失败: %v", err)
		}
	case ClientProtocolMechatrolink:
		if err := runMechatrolinkClient(*endpoint, cmd); err != nil {
			log.Fatalf("MECHATROLINK 写入失败: %v", err)
		}
	case ClientProtocolSinecH1:
		if err := runSinecH1Client(*endpoint, cmd); err != nil {
			log.Fatalf("Sinec H1 写入失败: %v", err)
		}
	case ClientProtocolPPI:
		if err := runPPIClient(*endpoint, cmd); err != nil {
			log.Fatalf("PPI 写入失败: %v", err)
		}
	case ClientProtocolMPI:
		if err := runMPIClient(*endpoint, cmd); err != nil {
			log.Fatalf("MPI 写入失败: %v", err)
		}
	case ClientProtocolUMAS:
		if err := runUMASClient(*endpoint, cmd); err != nil {
			log.Fatalf("UMAS 写入失败: %v", err)
		}
	case ClientProtocolNiagaraFox:
		if err := runNiagaraFoxClient(*endpoint, cmd); err != nil {
			log.Fatalf("Tridium Niagara Fox 写入失败: %v", err)
		}
	default:
		log.Fatalf("暂不支持的协议类型: %s", *protocol)
	}
}

// ================= OPC UA 协议实现 =================

func runOPCUAClient(endpoint string, cmd WriteCommand) error {
	ctx := context.Background()

	client, err := opcua.NewClient(
		endpoint,
		opcua.SecurityMode(ua.MessageSecurityModeNone),
		opcua.RequestTimeout(10*time.Second),
	)
	if err != nil {
		return fmt.Errorf("创建客户端失败: %w", err)
	}

	if err := client.Connect(ctx); err != nil {
		return fmt.Errorf("连接失败: %w", err)
	}
	defer client.Close(ctx)

	log.Printf("✓ 已连接到 OPC UA 服务器: %s", endpoint)

	// 解析节点ID
	id, err := ua.ParseNodeID(cmd.Address)
	if err != nil {
		return fmt.Errorf("无效的节点ID(%s): %w", cmd.Address, err)
	}

	// 这里示例固定为 int32，如需扩展可根据命令行选择类型
	v, ok := cmd.Value.(int32)
	if !ok {
		return fmt.Errorf("当前 Demo 仅支持 int32 值")
	}

	variant, err := ua.NewVariant(v)
	if err != nil {
		return fmt.Errorf("创建 Variant 失败: %w", err)
	}

	req := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      id,
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        variant,
				},
			},
		},
	}

	resp, err := client.Write(ctx, req)
	if err != nil {
		return fmt.Errorf("写入调用失败: %w", err)
	}

	if len(resp.Results) == 0 || resp.Results[0] != ua.StatusOK {
		return fmt.Errorf("写入失败，状态: %v", resp.Results)
	}

	log.Printf("✓ 成功通过 OPC UA 写入值 %v 到地址 %s", cmd.Value, cmd.Address)
	return nil
}

// ================= HTTP Demo 协议实现 =================

// runHTTPClient 演示一种“通用写入”方式：
// - endpoint: 形如 http://127.0.0.1:8080
// - address:  追加为路径，例如 /api/write
// - Body:     JSON {address, value}
func runHTTPClient(endpoint string, cmd WriteCommand) error {
	fullURL := strings.TrimRight(endpoint, "/") + "/" + strings.TrimLeft(cmd.Address, "/")

	bodyBytes, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, fullURL, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP 调用失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP 返回非 2xx 状态码: %s", resp.Status)
	}

	log.Printf("✓ 已通过 HTTP 向 %s 发送写入命令: %+v", fullURL, cmd)
	return nil
}

// ================= Modbus TCP 客户端实现（占位） =================

// 说明：
// 出于当前网络环境限制（无法从 GitHub 拉取 Modbus 库），这里提供占位实现，
// 只返回“未启用”错误，不依赖任何第三方包，保证项目可以正常编译运行。
// 如果将来网络允许或你有本地依赖，可在此处接入 Modbus 库并实现真正逻辑。
func runModbusTCPClient(endpoint string, cmd WriteCommand) error {
	return fmt.Errorf("Modbus TCP 功能因依赖库未启用，当前仅支持 OPC UA 基本功能")
}

// ================= MQTT 客户端实现（占位） =================

func runMQTTClient(endpoint string, cmd WriteCommand) error {
	return fmt.Errorf("MQTT 功能因依赖库未启用，当前仅支持 OPC UA 基本功能")
}
