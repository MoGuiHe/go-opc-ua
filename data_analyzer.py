"""
数据查询和分析工具
"""
import json
import sqlite3
from datetime import datetime, timedelta
from typing import List, Dict, Any
from data_store import DataStore

class DataAnalyzer:
    """数据分析工具"""
    
    def __init__(self, db_file: str = "factory_data.db"):
        self.data_store = DataStore(db_file)
    
    def get_latest_sensor_data(self, limit: int = 10, sensor_id: int = None) -> List[Dict]:
        """获取最新的传感器数据"""
        return self.data_store.get_sensor_data(limit=limit, sensor_id=sensor_id)
    
    def get_recent_alerts(self, hours: int = 24) -> List[Dict]:
        """获取最近的告警记录"""
        alerts = self.data_store.get_alerts(limit=1000)
        cutoff_time = (datetime.now() - timedelta(hours=hours)).isoformat()
        return [a for a in alerts if a['timestamp'] >= cutoff_time]
    
    def get_temperature_stats(self, sensor_id: int = None) -> Dict[str, float]:
        """获取温度统计"""
        data = self.data_store.get_sensor_data(limit=1000, sensor_id=sensor_id)
        temperatures = [d['temperature'] for d in data if d['temperature'] is not None]
        
        if not temperatures:
            return {
                'count': 0,
                'average': 0,
                'min': 0,
                'max': 0
            }
        
        return {
            'count': len(temperatures),
            'average': sum(temperatures) / len(temperatures),
            'min': min(temperatures),
            'max': max(temperatures)
        }
    
    def get_pressure_stats(self, sensor_id: int = None) -> Dict[str, float]:
        """获取压力统计"""
        data = self.data_store.get_sensor_data(limit=1000, sensor_id=sensor_id)
        pressures = [d['pressure'] for d in data if d['pressure'] is not None]
        
        if not pressures:
            return {
                'count': 0,
                'average': 0,
                'min': 0,
                'max': 0
            }
        
        return {
            'count': len(pressures),
            'average': sum(pressures) / len(pressures),
            'min': min(pressures),
            'max': max(pressures)
        }
    
    def export_to_json(self, output_file: str, limit: int = 1000) -> bool:
        """导出数据到JSON文件"""
        try:
            data = self.data_store.get_sensor_data(limit=limit)
            alerts = self.data_store.get_alerts(limit=limit)
            
            export_data = {
                'export_time': datetime.now().isoformat(),
                'sensor_data': data,
                'alerts': alerts,
                'temperature_stats': self.get_temperature_stats(),
                'pressure_stats': self.get_pressure_stats()
            }
            
            with open(output_file, 'w', encoding='utf-8') as f:
                json.dump(export_data, f, indent=2, ensure_ascii=False)
            
            print(f"Data exported to {output_file}")
            return True
        except Exception as e:
            print(f"Export failed: {e}")
            return False
    
    def print_summary(self) -> None:
        """打印数据摘要"""
        print("\n=== Factory Data Summary ===")
        print(f"Timestamp: {datetime.now().isoformat()}")
        
        # 最新的温度数据
        latest_temp_data = self.data_store.get_sensor_data(limit=1)
        if latest_temp_data:
            latest = latest_temp_data[0]
            print(f"\nLatest Sensor Data:")
            print(f"  Temperature: {latest['temperature']}°C")
            print(f"  Pressure: {latest['pressure']}")
            print(f"  Sensor ID: {latest['sensor_id']}")
            print(f"  Time: {latest['timestamp']}")
        
        # 统计数据
        temp_stats = self.get_temperature_stats()
        pressure_stats = self.get_pressure_stats()
        
        print(f"\nTemperature Statistics (last 1000 records):")
        print(f"  Count: {temp_stats['count']}")
        print(f"  Average: {temp_stats['average']:.2f}°C")
        print(f"  Min: {temp_stats['min']:.2f}°C")
        print(f"  Max: {temp_stats['max']:.2f}°C")
        
        print(f"\nPressure Statistics (last 1000 records):")
        print(f"  Count: {pressure_stats['count']}")
        print(f"  Average: {pressure_stats['average']:.2f}")
        print(f"  Min: {pressure_stats['min']:.2f}")
        print(f"  Max: {pressure_stats['max']:.2f}")
        
        # 最近的告警
        recent_alerts = self.get_recent_alerts(hours=24)
        print(f"\nRecent Alerts (last 24 hours): {len(recent_alerts)}")
        for alert in recent_alerts[:5]:
            print(f"  [{alert['timestamp']}] {alert['alert_type']}: {alert['message']}")
        
        print()

def main():
    """主函数"""
    analyzer = DataAnalyzer()
    
    print("OPC UA Server Data Analyzer")
    print("=" * 50)
    
    while True:
        print("\nOptions:")
        print("1. View latest sensor data")
        print("2. View temperature statistics")
        print("3. View pressure statistics")
        print("4. View recent alerts")
        print("5. Print summary")
        print("6. Export to JSON")
        print("7. Exit")
        
        choice = input("\nSelect option (1-7): ").strip()
        
        if choice == '1':
            data = analyzer.get_latest_sensor_data(limit=10)
            print(f"\nLatest 10 Sensor Records:")
            for record in data:
                print(f"  {record['timestamp']} - Temp: {record['temperature']}°C, "
                      f"Pressure: {record['pressure']}, Sensor ID: {record['sensor_id']}")
        
        elif choice == '2':
            stats = analyzer.get_temperature_stats()
            print(f"\nTemperature Statistics:")
            print(f"  Count: {stats['count']}")
            print(f"  Average: {stats['average']:.2f}°C")
            print(f"  Min: {stats['min']:.2f}°C")
            print(f"  Max: {stats['max']:.2f}°C")
        
        elif choice == '3':
            stats = analyzer.get_pressure_stats()
            print(f"\nPressure Statistics:")
            print(f"  Count: {stats['count']}")
            print(f"  Average: {stats['average']:.2f}")
            print(f"  Min: {stats['min']:.2f}")
            print(f"  Max: {stats['max']:.2f}")
        
        elif choice == '4':
            alerts = analyzer.get_recent_alerts(hours=24)
            print(f"\nRecent Alerts (last 24 hours): {len(alerts)}")
            for alert in alerts[:10]:
                print(f"  [{alert['timestamp']}] {alert['alert_type']}: {alert['message']}")
        
        elif choice == '5':
            analyzer.print_summary()
        
        elif choice == '6':
            filename = input("Enter output filename (default: data_export.json): ").strip()
            if not filename:
                filename = "data_export.json"
            analyzer.export_to_json(filename)
        
        elif choice == '7':
            print("Goodbye!")
            break
        
        else:
            print("Invalid option!")

if __name__ == "__main__":
    main()
