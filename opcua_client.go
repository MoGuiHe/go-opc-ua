package main

import (
"context"
"flag"
"log"
"time"

"github.com/gopcua/opcua"
"github.com/gopcua/opcua/ua"
)

func main() {
	endpoint := flag.String("endpoint", "opc.tcp://127.0.0.1:4840", "OPC UA 服务器端点")
	nodeID := flag.String("node", "ns=1;s=Demo.Static.Scalar.Int32", "要写入的节点 ID")
	value := flag.Int("value", 12345, "要写入的值")
	flag.Parse()

	// 连接到服务器
	ctx := context.Background()
	client, err := opcua.NewClient(*endpoint,
opcua.SecurityMode(ua.MessageSecurityModeNone),
opcua.RequestTimeout(10*time.Second),
)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	if err := client.Connect(ctx); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Close(ctx)

	log.Printf("✓ 已连接到服务器: %s", *endpoint)

	// 解析节点ID
	id, err := ua.ParseNodeID(*nodeID)
	if err != nil {
		log.Fatalf("无效的节点ID: %v", err)
	}

	// 创建Variant
	variant, err := ua.NewVariant(int32(*value))
	if err != nil {
		log.Fatalf("创建Variant失败: %v", err)
	}

	// 写入请求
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
		log.Fatalf("写入失败: %v", err)
	}

	if len(resp.Results) > 0 && resp.Results[0] != ua.StatusOK {
		log.Fatalf("写入失败，状态: %v", resp.Results[0])
	}

	log.Printf("✓ 成功写入值 %d 到节点 %s", *value, *nodeID)
}
