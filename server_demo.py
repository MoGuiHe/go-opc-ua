"""
改进的OPC UA服务器实现 (演示版本，无需OPC UA库)
"""
import asyncio
import json
import logging
from datetime import datetime
from typing import Optional
from config import Config
from data_store import DataStore

# 设置日志 (修复编码问题)
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    handlers=[
        logging.FileHandler(Config.LOG_FILE, encoding='utf-8'),
        logging.StreamHandler()
    ]
)
logger = logging.getLogger(__name__)

class OpcUaServerDemo:
    """演示版OPC UA服务器 (无需实际OPC UA库)"""
    
    def __init__(self):
        # 初始化数据存储
        self.data_store = DataStore(Config.DB_FILE) if Config.ENABLE_DATA_PERSISTENCE else None
        
        # 客户端连接跟踪
        self.connected_clients = set()
        self.client_data = {}
        
        # 存储的变量值
        self.variables = {
            'temperature': 0.0,
            'temperature_update': datetime.now().isoformat(),
            'pressure': 0.0,
            'pressure_update': datetime.now().isoformat(),
            'sensor_id': 0,
            'blockchain_data': '',
            'blockchain_update': datetime.now().isoformat(),
            'compute_center': 0.0,
            'compute_update': datetime.now().isoformat(),
            'status': 'Ready',
            'connected_clients': 0,
            'last_update': datetime.now().isoformat(),
        }
        
        logger.info("=" * 60)
        logger.info("OPC UA Server Demo - 初始化成功")
        logger.info("=" * 60)
    
    async def handle_client(self, reader, writer):
        """处理客户端连接"""
        addr = writer.get_extra_info('peername')
        client_id = f"{addr[0]}:{addr[1]}"
        
        self.connected_clients.add(client_id)
        self.client_data[client_id] = {'last_activity': datetime.now()}
        
        logger.info(f"✓ 客户端连接: {client_id}")
        self.variables['connected_clients'] = len(self.connected_clients)
        
        try:
            while True:
                try:
                    data = await asyncio.wait_for(reader.read(Config.TCP_BUFFER_SIZE), timeout=Config.TCP_TIMEOUT)
                except asyncio.TimeoutError:
                    logger.warning(f"⏱ 客户端超时: {client_id}")
                    break
                
                if not data:
                    break
                
                message = data.decode('utf-8', errors='ignore')
                logger.info(f"📨 接收数据 [{client_id}]: {message.strip()}")
                
                try:
                    json_data = json.loads(message)
                    self._process_data(json_data, client_id)
                except json.JSONDecodeError as e:
                    logger.error(f"❌ JSON解析错误 [{client_id}]: {e}")
                    try:
                        writer.write(b"ERROR: Invalid JSON\n")
                        await writer.drain()
                    except:
                        pass
                
                self.client_data[client_id]['last_activity'] = datetime.now()
        
        except Exception as e:
            logger.error(f"❌ 客户端错误 [{client_id}]: {e}")
        finally:
            self.connected_clients.discard(client_id)
            if client_id in self.client_data:
                del self.client_data[client_id]
            
            try:
                writer.close()
                await writer.wait_closed()
            except:
                pass
            
            logger.info(f"✗ 客户端断开: {client_id}")
            self.variables['connected_clients'] = len(self.connected_clients)
    
    def _process_data(self, json_data: dict, client_id: str) -> None:
        """处理接收到的数据"""
        try:
            timestamp = datetime.now().isoformat()
            
            # 更新温度
            if 'temperature' in json_data:
                temp_value = float(json_data['temperature'])
                self.variables['temperature'] = temp_value
                self.variables['temperature_update'] = timestamp
                logger.info(f"🌡️  温度更新: {temp_value}°C")
                self._check_temperature_alert(temp_value)
            
            # 更新压力
            if 'pressure' in json_data:
                pressure_value = float(json_data['pressure'])
                self.variables['pressure'] = pressure_value
                self.variables['pressure_update'] = timestamp
                logger.info(f"📊 压力更新: {pressure_value}")
                self._check_pressure_alert(pressure_value)
            
            # 更新传感器ID
            if 'sensor_id' in json_data:
                sensor_id = int(json_data['sensor_id'])
                self.variables['sensor_id'] = sensor_id
                logger.info(f"🔧 传感器ID: {sensor_id}")
            
            # 更新区块链数据
            if 'blockchain_data' in json_data:
                blockchain_data = str(json_data['blockchain_data'])
                self.variables['blockchain_data'] = blockchain_data
                self.variables['blockchain_update'] = timestamp
                logger.info(f"⛓️  区块链数据: {blockchain_data[:50]}...")
            
            # 更新算力中心
            if 'compute_center' in json_data:
                compute_value = float(json_data['compute_center'])
                self.variables['compute_center'] = compute_value
                self.variables['compute_update'] = timestamp
                logger.info(f"⚙️  算力中心: {compute_value}")
            
            # 更新最后更新时间
            self.variables['last_update'] = timestamp
            
            # 持久化数据
            if self.data_store:
                json_data['timestamp'] = timestamp
                json_data['client_id'] = client_id
                self.data_store.insert_sensor_data(json_data)
                logger.info(f"💾 数据已保存到数据库")
        
        except Exception as e:
            logger.error(f"❌ 数据处理错误: {e}")
    
    def _check_temperature_alert(self, temp_value: float) -> None:
        """检查温度告警"""
        if temp_value > Config.TEMP_WARNING_HIGH:
            alert_msg = f"🚨 温度过高: {temp_value}°C (阈值: {Config.TEMP_WARNING_HIGH}°C)"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("TEMP_HIGH", 0, alert_msg, temp_value, Config.TEMP_WARNING_HIGH)
        elif temp_value < Config.TEMP_WARNING_LOW:
            alert_msg = f"🚨 温度过低: {temp_value}°C (阈值: {Config.TEMP_WARNING_LOW}°C)"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("TEMP_LOW", 0, alert_msg, temp_value, Config.TEMP_WARNING_LOW)
    
    def _check_pressure_alert(self, pressure_value: float) -> None:
        """检查压力告警"""
        if pressure_value > Config.PRESSURE_WARNING_HIGH:
            alert_msg = f"🚨 压力过高: {pressure_value} (阈值: {Config.PRESSURE_WARNING_HIGH})"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("PRESSURE_HIGH", 0, alert_msg, pressure_value, Config.PRESSURE_WARNING_HIGH)
        elif pressure_value < Config.PRESSURE_WARNING_LOW:
            alert_msg = f"🚨 压力过低: {pressure_value} (阈值: {Config.PRESSURE_WARNING_LOW})"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("PRESSURE_LOW", 0, alert_msg, pressure_value, Config.PRESSURE_WARNING_LOW)
    
    async def start_tcp_servers(self):
        """启动TCP服务器"""
        start_port, end_port = Config.TCP_PORT_RANGE
        servers = []
        
        for port in range(start_port, min(start_port + 5, end_port)):  # 演示版只启动前5个端口
            try:
                server = await asyncio.start_server(
                    self.handle_client, 
                    Config.TCP_HOST, 
                    port
                )
                servers.append(server)
                logger.info(f'📡 TCP服务器启动: {Config.TCP_HOST}:{port}')
            except Exception as e:
                logger.error(f"❌ TCP服务器启动失败 (端口 {port}): {e}")
        
        if servers:
            logger.info(f"\n✓ TCP服务器就绪! 监听 {len(servers)} 个端口")
            logger.info(f"✓ 等待客户端连接...\n")
            try:
                await asyncio.gather(*[server.serve_forever() for server in servers])
            except KeyboardInterrupt:
                logger.info("服务器已停止")
        else:
            logger.error("❌ 没有TCP服务器启动成功")
    
    async def run(self):
        """运行服务器"""
        try:
            logger.info(f"\n{'='*60}")
            logger.info(f"  Python OPC UA Server - 演示版")
            logger.info(f"{'='*60}\n")
            
            logger.info(f"📋 配置信息:")
            logger.info(f"   • TCP端口范围: {Config.TCP_PORT_RANGE[0]}-{Config.TCP_PORT_RANGE[1]-1}")
            logger.info(f"   • 数据库文件: {Config.DB_FILE}")
            logger.info(f"   • 日志文件: {Config.LOG_FILE}")
            logger.info(f"   • 温度告警: {Config.TEMP_WARNING_LOW}°C ~ {Config.TEMP_WARNING_HIGH}°C")
            logger.info(f"   • 压力告警: {Config.PRESSURE_WARNING_LOW} ~ {Config.PRESSURE_WARNING_HIGH}")
            logger.info(f"\n")
            
            self.variables['status'] = 'Running'
            
            # 启动TCP服务器
            await self.start_tcp_servers()
        except KeyboardInterrupt:
            logger.info("\n✓ 服务器已被用户中断")
        except Exception as e:
            logger.error(f"❌ 服务器错误: {e}")
            self.variables['status'] = 'Error'
            raise
    
    def print_status(self) -> None:
        """打印当前状态"""
        logger.info(f"\n{'='*60}")
        logger.info("📊 服务器当前状态")
        logger.info(f"{'='*60}")
        logger.info(f"状态: {self.variables['status']}")
        logger.info(f"连接客户端: {self.variables['connected_clients']}")
        logger.info(f"温度: {self.variables['temperature']}°C")
        logger.info(f"压力: {self.variables['pressure']}")
        logger.info(f"传感器ID: {self.variables['sensor_id']}")
        logger.info(f"最后更新: {self.variables['last_update']}")
        logger.info(f"{'='*60}\n")

async def main():
    """主函数"""
    # 加载配置
    Config.load_from_file()
    
    # 创建并运行服务器
    opcua_server = OpcUaServerDemo()
    try:
        await opcua_server.run()
    except KeyboardInterrupt:
        logger.info("✓ 服务器已停止")
    except Exception as e:
        logger.error(f"❌ 服务器崩溃: {e}")

if __name__ == "__main__":
    asyncio.run(main())
