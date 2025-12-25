"""
配置管理模块
"""
import json
import os
from typing import Dict, Any

class Config:
    """配置类"""
    
    # OPC UA 配置
    OPCUA_ENDPOINT = "opc.tcp://0.0.0.0:4840/freeopcua/server/"
    OPCUA_SERVER_NAME = "Python OPC UA Factory Server"
    OPCUA_NAMESPACE_URI = "http://factory.opcua.server/factory"
    
    # TCP 服务器配置
    TCP_HOST = "0.0.0.0"
    TCP_PORT_RANGE = (50001, 50100)  # 50001 到 50099
    TCP_BUFFER_SIZE = 1024
    TCP_TIMEOUT = 30
    
    # 日志配置
    LOG_FILE = "server.log"
    LOG_LEVEL = "INFO"
    
    # 数据库配置
    DB_FILE = "factory_data.db"
    ENABLE_DATA_PERSISTENCE = True
    
    # 重连配置
    RECONNECT_TIMEOUT = 5
    MAX_RECONNECT_ATTEMPTS = 3
    
    # 警告阈值
    TEMP_WARNING_HIGH = 80.0
    TEMP_WARNING_LOW = 0.0
    PRESSURE_WARNING_HIGH = 2000.0
    PRESSURE_WARNING_LOW = 800.0

    @classmethod
    def load_from_file(cls, config_file: str = "config.json") -> None:
        """从配置文件加载配置"""
        if os.path.exists(config_file):
            try:
                with open(config_file, 'r', encoding='utf-8') as f:
                    config_data = json.load(f)
                    for key, value in config_data.items():
                        if hasattr(cls, key):
                            setattr(cls, key, value)
            except Exception as e:
                print(f"Failed to load config file: {e}")
    
    @classmethod
    def save_to_file(cls, config_file: str = "config.json") -> None:
        """保存配置到文件"""
        config_data = {
            key: getattr(cls, key) for key in dir(cls)
            if not key.startswith('_') and key.isupper()
        }
        try:
            with open(config_file, 'w', encoding='utf-8') as f:
                json.dump(config_data, f, indent=2, ensure_ascii=False)
        except Exception as e:
            print(f"Failed to save config file: {e}")
