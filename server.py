"""
改进的OPC UA服务器实现
"""
import asyncio
import json
import logging
from datetime import datetime
from typing import Optional
from opcua import Server, ua
from config import Config
from data_store import DataStore

# 设置日志
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    handlers=[
        logging.FileHandler(Config.LOG_FILE),
        logging.StreamHandler()
    ]
)
logger = logging.getLogger(__name__)

class OpcUaServer:
    def __init__(self):
        self.server = Server()
        self.server.set_endpoint(Config.OPCUA_ENDPOINT)
        self.server.set_server_name(Config.OPCUA_SERVER_NAME)
        
        # 创建命名空间
        self.idx = self.server.register_namespace(Config.OPCUA_NAMESPACE_URI)
        
        # 初始化数据存储
        self.data_store = DataStore(Config.DB_FILE) if Config.ENABLE_DATA_PERSISTENCE else None
        
        # 客户端连接跟踪
        self.connected_clients = set()
        self.client_data = {}
        
        self._setup_variables()
    
    def _setup_variables(self) -> None:
        """设置OPC UA变量"""
        try:
            objects = self.server.get_objects_node()
            
            # 创建工厂对象
            factory_obj = objects.add_object(self.idx, "Factory")
            
            # 温度传感器组
            temp_group = factory_obj.add_object(self.idx, "Temperature")
            self.temperature_var = temp_group.add_variable(self.idx, "Value", 0.0)
            self.temperature_var.set_writable()
            self.temp_timestamp = temp_group.add_variable(self.idx, "LastUpdate", datetime.now().isoformat())
            self.temp_timestamp.set_writable()
            
            # 压力传感器组
            pressure_group = factory_obj.add_object(self.idx, "Pressure")
            self.pressure_var = pressure_group.add_variable(self.idx, "Value", 0.0)
            self.pressure_var.set_writable()
            self.pressure_timestamp = pressure_group.add_variable(self.idx, "LastUpdate", datetime.now().isoformat())
            self.pressure_timestamp.set_writable()
            
            # 传感器ID
            sensor_group = factory_obj.add_object(self.idx, "Sensor")
            self.sensor_id_var = sensor_group.add_variable(self.idx, "ID", 0)
            self.sensor_id_var.set_writable()
            
            # 区块链数据组
            blockchain_group = factory_obj.add_object(self.idx, "Blockchain")
            self.blockchain_var = blockchain_group.add_variable(self.idx, "Data", "")
            self.blockchain_var.set_writable()
            self.blockchain_timestamp = blockchain_group.add_variable(self.idx, "LastUpdate", datetime.now().isoformat())
            self.blockchain_timestamp.set_writable()
            
            # 算力中心组
            compute_group = factory_obj.add_object(self.idx, "ComputeCenter")
            self.compute_var = compute_group.add_variable(self.idx, "Value", 0.0)
            self.compute_var.set_writable()
            self.compute_timestamp = compute_group.add_variable(self.idx, "LastUpdate", datetime.now().isoformat())
            self.compute_timestamp.set_writable()
            
            # 系统状态组
            status_group = factory_obj.add_object(self.idx, "System")
            self.status_var = status_group.add_variable(self.idx, "Status", "Ready")
            self.status_var.set_writable()
            self.connected_clients_var = status_group.add_variable(self.idx, "ConnectedClients", 0)
            self.connected_clients_var.set_writable()
            self.last_update_var = status_group.add_variable(self.idx, "LastUpdate", datetime.now().isoformat())
            self.last_update_var.set_writable()
            
            logger.info("OPC UA variables initialized successfully")
        except Exception as e:
            logger.error(f"Failed to setup variables: {e}")
            raise
    
    async def handle_client(self, reader, writer):
        """处理客户端连接"""
        addr = writer.get_extra_info('peername')
        client_id = f"{addr[0]}:{addr[1]}"
        
        self.connected_clients.add(client_id)
        self.client_data[client_id] = {'last_activity': datetime.now()}
        
        logger.info(f"Client connected: {client_id}")
        self.connected_clients_var.set_value(len(self.connected_clients))
        
        try:
            while True:
                try:
                    data = await asyncio.wait_for(reader.read(Config.TCP_BUFFER_SIZE), timeout=Config.TCP_TIMEOUT)
                except asyncio.TimeoutError:
                    logger.warning(f"Timeout for client {client_id}")
                    break
                
                if not data:
                    break
                
                message = data.decode('utf-8', errors='ignore')
                logger.info(f"Received from {client_id}: {message}")
                
                try:
                    json_data = json.loads(message)
                    self._process_data(json_data, client_id)
                except json.JSONDecodeError as e:
                    logger.error(f"Invalid JSON from {client_id}: {e}")
                    # 尝试反馈错误
                    try:
                        writer.write(b"ERROR: Invalid JSON\n")
                        await writer.drain()
                    except:
                        pass
                
                self.client_data[client_id]['last_activity'] = datetime.now()
        
        except Exception as e:
            logger.error(f"Error handling client {client_id}: {e}")
        finally:
            self.connected_clients.discard(client_id)
            if client_id in self.client_data:
                del self.client_data[client_id]
            
            try:
                writer.close()
                await writer.wait_closed()
            except:
                pass
            
            logger.info(f"Client disconnected: {client_id}")
            self.connected_clients_var.set_value(len(self.connected_clients))
    
    def _process_data(self, json_data: dict, client_id: str) -> None:
        """处理接收到的数据"""
        try:
            timestamp = datetime.now().isoformat()
            
            # 更新温度
            if 'temperature' in json_data:
                temp_value = float(json_data['temperature'])
                self.temperature_var.set_value(temp_value)
                self.temp_timestamp.set_value(timestamp)
                logger.info(f"Updated Temperature to {temp_value} from {client_id}")
                
                # 检查告警
                self._check_temperature_alert(temp_value)
            
            # 更新压力
            if 'pressure' in json_data:
                pressure_value = float(json_data['pressure'])
                self.pressure_var.set_value(pressure_value)
                self.pressure_timestamp.set_value(timestamp)
                logger.info(f"Updated Pressure to {pressure_value} from {client_id}")
                
                # 检查告警
                self._check_pressure_alert(pressure_value)
            
            # 更新传感器ID
            if 'sensor_id' in json_data:
                sensor_id = int(json_data['sensor_id'])
                self.sensor_id_var.set_value(sensor_id)
                logger.info(f"Updated SensorID to {sensor_id} from {client_id}")
            
            # 更新区块链数据
            if 'blockchain_data' in json_data:
                blockchain_data = str(json_data['blockchain_data'])
                self.blockchain_var.set_value(blockchain_data)
                self.blockchain_timestamp.set_value(timestamp)
                logger.info(f"Updated BlockchainData from {client_id}")
            
            # 更新算力中心
            if 'compute_center' in json_data:
                compute_value = float(json_data['compute_center'])
                self.compute_var.set_value(compute_value)
                self.compute_timestamp.set_value(timestamp)
                logger.info(f"Updated ComputeCenter to {compute_value} from {client_id}")
            
            # 更新最后更新时间
            self.last_update_var.set_value(timestamp)
            
            # 持久化数据
            if self.data_store:
                json_data['timestamp'] = timestamp
                json_data['client_id'] = client_id
                self.data_store.insert_sensor_data(json_data)
        
        except Exception as e:
            logger.error(f"Error processing data: {e}")
    
    def _check_temperature_alert(self, temp_value: float) -> None:
        """检查温度告警"""
        if temp_value > Config.TEMP_WARNING_HIGH:
            alert_msg = f"Temperature too high: {temp_value}°C"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("TEMP_HIGH", 0, alert_msg, temp_value, Config.TEMP_WARNING_HIGH)
        elif temp_value < Config.TEMP_WARNING_LOW:
            alert_msg = f"Temperature too low: {temp_value}°C"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("TEMP_LOW", 0, alert_msg, temp_value, Config.TEMP_WARNING_LOW)
    
    def _check_pressure_alert(self, pressure_value: float) -> None:
        """检查压力告警"""
        if pressure_value > Config.PRESSURE_WARNING_HIGH:
            alert_msg = f"Pressure too high: {pressure_value}"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("PRESSURE_HIGH", 0, alert_msg, pressure_value, Config.PRESSURE_WARNING_HIGH)
        elif pressure_value < Config.PRESSURE_WARNING_LOW:
            alert_msg = f"Pressure too low: {pressure_value}"
            logger.warning(alert_msg)
            if self.data_store:
                self.data_store.insert_alert("PRESSURE_LOW", 0, alert_msg, pressure_value, Config.PRESSURE_WARNING_LOW)
    
    async def start_tcp_servers(self):
        """启动TCP服务器"""
        start_port, end_port = Config.TCP_PORT_RANGE
        servers = []
        
        for port in range(start_port, end_port):
            try:
                server = await asyncio.start_server(
                    self.handle_client, 
                    Config.TCP_HOST, 
                    port
                )
                servers.append(server)
                logger.info(f'TCP Server listening on {Config.TCP_HOST}:{port}')
            except Exception as e:
                logger.error(f"Failed to start TCP server on port {port}: {e}")
        
        if servers:
            async with asyncio.gather(*[server.serve_forever() for server in servers], return_exceptions=True):
                await asyncio.Future()
        else:
            logger.error("No TCP servers started successfully")
    
    async def run(self):
        """运行服务器"""
        try:
            # 启动OPC UA服务器
            await self.server.init()
            await self.server.start()
            logger.info(f"OPC UA Server started on {Config.OPCUA_ENDPOINT}")
            self.status_var.set_value("Running")
            
            # 启动TCP服务器
            await self.start_tcp_servers()
        except Exception as e:
            logger.error(f"Server error: {e}")
            self.status_var.set_value("Error")
            raise
        finally:
            await self.server.stop()
            logger.info("OPC UA Server stopped")

async def main():
    """主函数"""
    # 加载配置
    Config.load_from_file()
    
    # 创建并运行服务器
    opcua_server = OpcUaServer()
    try:
        await opcua_server.run()
    except KeyboardInterrupt:
        logger.info("Server interrupted by user")
    except Exception as e:
        logger.error(f"Server crashed: {e}")

if __name__ == "__main__":
    asyncio.run(main())