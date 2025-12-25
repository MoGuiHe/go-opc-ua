"""
简单的测试客户端
"""
import socket
import json
import time

def send_data(port, data):
    """发送数据到服务器"""
    try:
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.connect(('localhost', port))
        message = json.dumps(data) + '\n'
        sock.sendall(message.encode())
        print(f"[发送成功] 端口 {port}: {data}")
        sock.close()
        return True
    except Exception as e:
        print(f"[错误] 端口 {port}: {e}")
        return False

# 测试数据
test_data = [
    {
        "sensor_id": 1,
        "temperature": 25.5,
        "pressure": 1013.25,
        "blockchain_data": "block_abc123",
        "compute_center": 42.5
    },
    {
        "sensor_id": 2,
        "temperature": 35.0,
        "pressure": 950.0,
        "blockchain_data": "block_xyz789",
        "compute_center": 55.0
    },
    {
        "sensor_id": 3,
        "temperature": 15.0,
        "pressure": 1050.0,
        "blockchain_data": "block_def456",
        "compute_center": 30.0
    }
]

print("=" * 60)
print("OPC UA Server - 简单测试客户端")
print("=" * 60 + "\n")

# 发送测试数据
for i, data in enumerate(test_data):
    print(f"\n[测试 {i+1}] 发送传感器数据...")
    send_data(50001 + (i % 5), data)
    time.sleep(1)

print("\n" + "=" * 60)
print("所有测试完成!")
print("=" * 60)
