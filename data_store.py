"""
数据持久化模块
"""
import sqlite3
import json
from datetime import datetime
from typing import Dict, Any, List
import logging

logger = logging.getLogger(__name__)

class DataStore:
    """数据存储类"""
    
    def __init__(self, db_file: str = "factory_data.db"):
        self.db_file = db_file
        self.init_database()
    
    def init_database(self) -> None:
        """初始化数据库"""
        try:
            conn = sqlite3.connect(self.db_file)
            cursor = conn.cursor()
            
            # 创建数据表
            cursor.execute("""
                CREATE TABLE IF NOT EXISTS sensor_data (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    timestamp TEXT NOT NULL,
                    sensor_id INTEGER,
                    temperature REAL,
                    pressure REAL,
                    blockchain_data TEXT,
                    compute_center REAL,
                    raw_data TEXT
                )
            """)
            
            # 创建告警表
            cursor.execute("""
                CREATE TABLE IF NOT EXISTS alerts (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    timestamp TEXT NOT NULL,
                    alert_type TEXT NOT NULL,
                    message TEXT,
                    sensor_id INTEGER,
                    value REAL,
                    threshold REAL
                )
            """)
            
            conn.commit()
            conn.close()
            logger.info(f"Database initialized: {self.db_file}")
        except Exception as e:
            logger.error(f"Failed to initialize database: {e}")
    
    def insert_sensor_data(self, data: Dict[str, Any]) -> bool:
        """插入传感器数据"""
        try:
            conn = sqlite3.connect(self.db_file)
            cursor = conn.cursor()
            
            timestamp = data.get('timestamp', datetime.now().isoformat())
            sensor_id = data.get('sensor_id')
            temperature = data.get('temperature')
            pressure = data.get('pressure')
            blockchain_data = data.get('blockchain_data', '')
            compute_center = data.get('compute_center')
            raw_data = json.dumps(data)
            
            cursor.execute("""
                INSERT INTO sensor_data 
                (timestamp, sensor_id, temperature, pressure, blockchain_data, compute_center, raw_data)
                VALUES (?, ?, ?, ?, ?, ?, ?)
            """, (timestamp, sensor_id, temperature, pressure, blockchain_data, compute_center, raw_data))
            
            conn.commit()
            conn.close()
            return True
        except Exception as e:
            logger.error(f"Failed to insert sensor data: {e}")
            return False
    
    def insert_alert(self, alert_type: str, sensor_id: int, message: str, 
                    value: float = None, threshold: float = None) -> bool:
        """插入告警记录"""
        try:
            conn = sqlite3.connect(self.db_file)
            cursor = conn.cursor()
            
            timestamp = datetime.now().isoformat()
            
            cursor.execute("""
                INSERT INTO alerts (timestamp, alert_type, message, sensor_id, value, threshold)
                VALUES (?, ?, ?, ?, ?, ?)
            """, (timestamp, alert_type, message, sensor_id, value, threshold))
            
            conn.commit()
            conn.close()
            return True
        except Exception as e:
            logger.error(f"Failed to insert alert: {e}")
            return False
    
    def get_sensor_data(self, limit: int = 100, sensor_id: int = None) -> List[Dict]:
        """获取传感器数据"""
        try:
            conn = sqlite3.connect(self.db_file)
            conn.row_factory = sqlite3.Row
            cursor = conn.cursor()
            
            if sensor_id:
                cursor.execute("""
                    SELECT * FROM sensor_data 
                    WHERE sensor_id = ? 
                    ORDER BY timestamp DESC 
                    LIMIT ?
                """, (sensor_id, limit))
            else:
                cursor.execute("""
                    SELECT * FROM sensor_data 
                    ORDER BY timestamp DESC 
                    LIMIT ?
                """, (limit,))
            
            rows = cursor.fetchall()
            conn.close()
            
            return [dict(row) for row in rows]
        except Exception as e:
            logger.error(f"Failed to get sensor data: {e}")
            return []
    
    def get_alerts(self, limit: int = 100) -> List[Dict]:
        """获取告警记录"""
        try:
            conn = sqlite3.connect(self.db_file)
            conn.row_factory = sqlite3.Row
            cursor = conn.cursor()
            
            cursor.execute("""
                SELECT * FROM alerts 
                ORDER BY timestamp DESC 
                LIMIT ?
            """, (limit,))
            
            rows = cursor.fetchall()
            conn.close()
            
            return [dict(row) for row in rows]
        except Exception as e:
            logger.error(f"Failed to get alerts: {e}")
            return []
