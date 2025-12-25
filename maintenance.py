"""
系统运维脚本
"""
import os
import sqlite3
import shutil
from datetime import datetime
from pathlib import Path

class SystemMaintenance:
    """系统维护工具"""
    
    def __init__(self, db_file: str = "factory_data.db", log_file: str = "server.log"):
        self.db_file = db_file
        self.log_file = log_file
    
    def get_db_size(self) -> str:
        """获取数据库文件大小"""
        if os.path.exists(self.db_file):
            size = os.path.getsize(self.db_file)
            return self._format_size(size)
        return "Database not found"
    
    def get_log_size(self) -> str:
        """获取日志文件大小"""
        if os.path.exists(self.log_file):
            size = os.path.getsize(self.log_file)
            return self._format_size(size)
        return "Log file not found"
    
    @staticmethod
    def _format_size(size: int) -> str:
        """格式化文件大小"""
        for unit in ['B', 'KB', 'MB', 'GB']:
            if size < 1024:
                return f"{size:.2f} {unit}"
            size /= 1024
        return f"{size:.2f} TB"
    
    def backup_database(self, backup_dir: str = "backups") -> bool:
        """备份数据库"""
        try:
            if not os.path.exists(backup_dir):
                os.makedirs(backup_dir)
            
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            backup_file = os.path.join(backup_dir, f"factory_data_{timestamp}.db")
            
            shutil.copy2(self.db_file, backup_file)
            print(f"Database backed up to: {backup_file}")
            return True
        except Exception as e:
            print(f"Backup failed: {e}")
            return False
    
    def backup_log(self, backup_dir: str = "backups") -> bool:
        """备份日志文件"""
        try:
            if not os.path.exists(backup_dir):
                os.makedirs(backup_dir)
            
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            backup_file = os.path.join(backup_dir, f"server_{timestamp}.log")
            
            shutil.copy2(self.log_file, backup_file)
            print(f"Log file backed up to: {backup_file}")
            return True
        except Exception as e:
            print(f"Log backup failed: {e}")
            return False
    
    def clear_old_data(self, days: int = 30) -> int:
        """清理旧数据"""
        try:
            from datetime import timedelta
            conn = sqlite3.connect(self.db_file)
            cursor = conn.cursor()
            
            cutoff_date = (datetime.now() - timedelta(days=days)).isoformat()
            
            # 删除旧的传感器数据
            cursor.execute("DELETE FROM sensor_data WHERE timestamp < ?", (cutoff_date,))
            deleted_rows = cursor.rowcount
            
            # 删除旧的告警记录
            cursor.execute("DELETE FROM alerts WHERE timestamp < ?", (cutoff_date,))
            deleted_rows += cursor.rowcount
            
            conn.commit()
            conn.close()
            
            print(f"Deleted {deleted_rows} old records (older than {days} days)")
            return deleted_rows
        except Exception as e:
            print(f"Failed to clear old data: {e}")
            return 0
    
    def rotate_log(self, max_size_mb: int = 100, backup_dir: str = "backups") -> bool:
        """轮换日志文件"""
        try:
            if os.path.exists(self.log_file):
                size_mb = os.path.getsize(self.log_file) / (1024 * 1024)
                
                if size_mb > max_size_mb:
                    if not os.path.exists(backup_dir):
                        os.makedirs(backup_dir)
                    
                    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
                    backup_file = os.path.join(backup_dir, f"server_{timestamp}.log")
                    
                    shutil.move(self.log_file, backup_file)
                    print(f"Log rotated to: {backup_file}")
                    return True
            
            return False
        except Exception as e:
            print(f"Log rotation failed: {e}")
            return False
    
    def get_database_stats(self) -> dict:
        """获取数据库统计信息"""
        try:
            conn = sqlite3.connect(self.db_file)
            cursor = conn.cursor()
            
            # 获取传感器数据记录数
            cursor.execute("SELECT COUNT(*) FROM sensor_data")
            sensor_count = cursor.fetchone()[0]
            
            # 获取告警记录数
            cursor.execute("SELECT COUNT(*) FROM alerts")
            alert_count = cursor.fetchone()[0]
            
            # 获取最早的记录
            cursor.execute("SELECT MIN(timestamp) FROM sensor_data")
            earliest = cursor.fetchone()[0]
            
            # 获取最晚的记录
            cursor.execute("SELECT MAX(timestamp) FROM sensor_data")
            latest = cursor.fetchone()[0]
            
            conn.close()
            
            return {
                'sensor_records': sensor_count,
                'alert_records': alert_count,
                'earliest_data': earliest,
                'latest_data': latest
            }
        except Exception as e:
            print(f"Failed to get database stats: {e}")
            return {}
    
    def print_status(self) -> None:
        """打印系统状态"""
        print("\n=== System Status ===")
        print(f"Timestamp: {datetime.now().isoformat()}")
        print(f"\nDatabase:")
        print(f"  File: {self.db_file}")
        print(f"  Size: {self.get_db_size()}")
        
        stats = self.get_database_stats()
        if stats:
            print(f"  Sensor Records: {stats.get('sensor_records', 0)}")
            print(f"  Alert Records: {stats.get('alert_records', 0)}")
            print(f"  Earliest Data: {stats.get('earliest_data', 'N/A')}")
            print(f"  Latest Data: {stats.get('latest_data', 'N/A')}")
        
        print(f"\nLog File:")
        print(f"  File: {self.log_file}")
        print(f"  Size: {self.get_log_size()}")
        print()

def main():
    """主函数"""
    maintenance = SystemMaintenance()
    
    print("OPC UA Server Maintenance Tool")
    print("=" * 50)
    
    while True:
        print("\nOptions:")
        print("1. View system status")
        print("2. Backup database")
        print("3. Backup log file")
        print("4. Rotate log file")
        print("5. Clear old data")
        print("6. Exit")
        
        choice = input("\nSelect option (1-6): ").strip()
        
        if choice == '1':
            maintenance.print_status()
        
        elif choice == '2':
            maintenance.backup_database()
        
        elif choice == '3':
            maintenance.backup_log()
        
        elif choice == '4':
            max_size = input("Enter max log size in MB (default 100): ").strip()
            max_size = int(max_size) if max_size else 100
            maintenance.rotate_log(max_size_mb=max_size)
        
        elif choice == '5':
            days = input("Enter number of days to keep (default 30): ").strip()
            days = int(days) if days else 30
            maintenance.clear_old_data(days=days)
        
        elif choice == '6':
            print("Goodbye!")
            break
        
        else:
            print("Invalid option!")

if __name__ == "__main__":
    main()
