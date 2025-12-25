#!/usr/bin/env python3
"""
测试客户端 - 向OPC UA服务器发送模拟传感器数据
Usage: python3 test_client.py --host localhost --port 50001
"""

import json
import socket
import struct
import argparse
import time
from datetime import datetime
import random

def create_sensor_data(device_id, sensor_id, data_type, value, unit):
    """创建传感器数据"""
    return {
        "device_id": device_id,
        "sensor_id": sensor_id,
        "data_type": data_type,
        "value": value,
        "unit": unit,
        "status": "normal" if 0 <= value <= 100 else "warning",
        "timestamp": datetime.now().isoformat() + "Z",
        "raw_data": str(value)
    }

def create_data_packet(packet_id, sensor_data_list):
    """创建数据包"""
    return {
        "packet_id": packet_id,
        "source_type": "adapter",
        "protocol": "opcua",
        "timestamp": datetime.now().isoformat() + "Z",
        "data": sensor_data_list,
        "hash": "test_hash_123"
    }

def send_to_server(host, port, data_packet):
    """发送数据包到服务器"""
    try:
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.connect((host, int(port)))
        
        # 序列化为JSON
        json_data = json.dumps(data_packet).encode('utf-8')
        
        # 创建带长度前缀的数据包
        data_len = len(json_data)
        length_header = struct.pack('>I', data_len)  # 4字节大端序长度
        
        # 发送
        sock.sendall(length_header + json_data)
        print(f"✓ Sent packet {data_packet['packet_id']} ({data_len} bytes)")
        
        # 接收ACK
        ack = sock.recv(6)
        if len(ack) > 0:
            print(f"✓ Received ACK: {ack.hex()}")
        
        sock.close()
        return True
    except Exception as e:
        print(f"✗ Error: {e}")
        return False

def simulate_continuous(host, port, duration=60, interval=5):
    """模拟连续的传感器数据"""
    start_time = time.time()
    packet_count = 0
    
    print(f"\n=== Continuous Simulation (duration: {duration}s, interval: {interval}s) ===")
    
    while time.time() - start_time < duration:
        packet_count += 1
        packet_id = f"pkt_{packet_count:03d}_{datetime.now().strftime('%Y%m%d_%H%M%S')}"
        
        # 生成多个设备的数据
        sensor_data = [
            create_sensor_data("machine_001", "temp_sensor_01", "temperature", 
                             65.5 + random.uniform(-5, 5), "°C"),
            create_sensor_data("machine_001", "pressure_sensor_01", "pressure", 
                             101.3 + random.uniform(-5, 5), "kPa"),
            create_sensor_data("machine_002", "temp_sensor_02", "temperature", 
                             72.3 + random.uniform(-3, 3), "°C"),
            create_sensor_data("machine_002", "vibration_sensor_01", "vibration", 
                             0.5 + random.uniform(-0.1, 0.1), "mm/s"),
        ]
        
        packet = create_data_packet(packet_id, sensor_data)
        send_to_server(host, port, packet)
        
        print(f"  Sensors: {len(sensor_data)} | Temp: {sensor_data[0]['value']:.1f}°C")
        
        time.sleep(interval)
    
    print(f"\n✓ Simulation completed! Sent {packet_count} packets")

def simulate_single(host, port):
    """发送单个测试数据包"""
    print("\n=== Single Data Packet ===")
    
    sensor_data = [
        create_sensor_data("machine_001", "temp_sensor_01", "temperature", 68.5, "°C"),
        create_sensor_data("machine_001", "pressure_sensor_01", "pressure", 102.5, "kPa"),
        create_sensor_data("machine_002", "temp_sensor_02", "temperature", 71.0, "°C"),
    ]
    
    packet = create_data_packet("test_packet_001", sensor_data)
    send_to_server(host, port, packet)

def main():
    parser = argparse.ArgumentParser(description='Test client for OPC UA server')
    parser.add_argument('--host', default='localhost', help='Server host')
    parser.add_argument('--port', default='50001', help='Server port')
    parser.add_argument('--mode', choices=['single', 'continuous'], default='single',
                       help='Test mode')
    parser.add_argument('--duration', type=int, default=60,
                       help='Duration for continuous mode (seconds)')
    parser.add_argument('--interval', type=int, default=5,
                       help='Interval between packets (seconds)')
    
    args = parser.parse_args()
    
    print(f"\n{'='*50}")
    print(f"OPC UA Server Test Client")
    print(f"{'='*50}")
    print(f"Target: {args.host}:{args.port}")
    print(f"Mode: {args.mode}")
    
    try:
        if args.mode == 'single':
            simulate_single(args.host, args.port)
        else:
            simulate_continuous(args.host, args.port, args.duration, args.interval)
    except KeyboardInterrupt:
        print("\n\n✓ Test stopped by user")
    except Exception as e:
        print(f"\n✗ Test failed: {e}")

if __name__ == '__main__':
    main()
