"""
OPC UA 客户端测试脚本
"""
import asyncio
import json
import socket
import time
from typing import Dict, Any

class TestClient:
    """测试客户端"""
    
    def __init__(self, host: str = "localhost", port: int = 50001):
        self.host = host
        self.port = port
        self.reader = None
        self.writer = None
    
    async def connect(self) -> bool:
        """连接到服务器"""
        try:
            self.reader, self.writer = await asyncio.open_connection(self.host, self.port)
            print(f"Connected to {self.host}:{self.port}")
            return True
        except Exception as e:
            print(f"Failed to connect: {e}")
            return False
    
    async def send_data(self, data: Dict[str, Any]) -> bool:
        """发送数据"""
        try:
            json_str = json.dumps(data)
            self.writer.write(json_str.encode() + b'\n')
            await self.writer.drain()
            print(f"Sent: {json_str}")
            return True
        except Exception as e:
            print(f"Failed to send data: {e}")
            return False
    
    async def close(self) -> None:
        """关闭连接"""
        if self.writer:
            try:
                self.writer.close()
                await self.writer.wait_closed()
                print("Connection closed")
            except Exception as e:
                print(f"Error closing connection: {e}")
    
    async def send_sensor_data(self, sensor_id: int, temperature: float, pressure: float) -> bool:
        """发送传感器数据"""
        data = {
            "sensor_id": sensor_id,
            "temperature": temperature,
            "pressure": pressure,
            "blockchain_data": f"block_{time.time()}",
            "compute_center": 42.5
        }
        return await self.send_data(data)

async def test_single_client():
    """测试单个客户端"""
    print("=== Testing Single Client ===")
    client = TestClient("localhost", 50001)
    
    if not await client.connect():
        return
    
    # 发送几条数据
    for i in range(3):
        temperature = 20.0 + i * 5
        pressure = 1013.0 + i * 10
        await client.send_sensor_data(1, temperature, pressure)
        await asyncio.sleep(1)
    
    await client.close()

async def test_multiple_clients():
    """测试多个客户端"""
    print("\n=== Testing Multiple Clients ===")
    clients = []
    
    # 创建多个客户端，使用不同的端口
    for port_offset in range(3):
        port = 50001 + port_offset
        client = TestClient("localhost", port)
        if await client.connect():
            clients.append(client)
        await asyncio.sleep(0.5)
    
    # 并发发送数据
    async def send_data_task(client, sensor_id):
        for i in range(2):
            temperature = 20.0 + sensor_id * 5 + i
            pressure = 1013.0 + sensor_id * 10 + i
            await client.send_sensor_data(sensor_id, temperature, pressure)
            await asyncio.sleep(2)
    
    tasks = [send_data_task(client, i) for i, client in enumerate(clients)]
    await asyncio.gather(*tasks)
    
    # 关闭所有客户端
    for client in clients:
        await client.close()

async def test_invalid_json():
    """测试无效JSON"""
    print("\n=== Testing Invalid JSON ===")
    client = TestClient("localhost", 50001)
    
    if not await client.connect():
        return
    
    # 发送无效JSON
    try:
        client.writer.write(b"Invalid JSON data\n")
        await client.writer.drain()
        print("Sent invalid JSON")
    except Exception as e:
        print(f"Error: {e}")
    
    await asyncio.sleep(1)
    await client.close()

async def main():
    """主函数"""
    print("OPC UA Server Test Client\n")
    
    # 运行测试
    try:
        await test_single_client()
        await test_multiple_clients()
        await test_invalid_json()
    except Exception as e:
        print(f"Test error: {e}")

if __name__ == "__main__":
    asyncio.run(main())
