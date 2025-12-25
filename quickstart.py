#!/usr/bin/env python
# -*- coding: utf-8 -*-
"""
OPC UA Server 快速启动脚本
"""

import os
import sys
import subprocess
import platform

def install_dependencies():
    """安装依赖"""
    print("=" * 60)
    print("安装依赖包...")
    print("=" * 60)
    
    try:
        subprocess.check_call([sys.executable, "-m", "pip", "install", "-r", "requirements.txt"])
        print("\n✓ 依赖安装成功!")
        return True
    except Exception as e:
        print(f"\n✗ 依赖安装失败: {e}")
        return False

def start_server():
    """启动服务器"""
    print("\n" + "=" * 60)
    print("启动OPC UA服务器...")
    print("=" * 60)
    print("\n服务器日志:")
    print("-" * 60)
    
    try:
        subprocess.run([sys.executable, "server.py"])
    except KeyboardInterrupt:
        print("\n\n服务器已停止")
    except Exception as e:
        print(f"\n✗ 启动失败: {e}")

def show_menu():
    """显示菜单"""
    print("\n" + "=" * 60)
    print("OPC UA Server - 快速启动菜单")
    print("=" * 60)
    print("\n选项:")
    print("1. 安装依赖")
    print("2. 启动服务器")
    print("3. 运行测试客户端")
    print("4. 查看数据分析工具")
    print("5. 运行系统维护工具")
    print("6. 查看日志")
    print("7. 退出")
    print()

def view_log():
    """查看日志"""
    if os.path.exists("server.log"):
        print("\n" + "=" * 60)
        print("服务器日志 (最后100行):")
        print("-" * 60)
        try:
            with open("server.log", "r", encoding="utf-8") as f:
                lines = f.readlines()
                for line in lines[-100:]:
                    print(line.rstrip())
        except Exception as e:
            print(f"无法读取日志: {e}")
    else:
        print("日志文件不存在")

def main():
    """主函数"""
    print("\n")
    print("╔" + "=" * 58 + "╗")
    print("║" + " " * 58 + "║")
    print("║" + "  欢迎使用 Python OPC UA Server for Factory".center(58) + "║")
    print("║" + " " * 58 + "║")
    print("╚" + "=" * 58 + "╝")
    print()
    print("系统信息:")
    print(f"  Python版本: {sys.version.split()[0]}")
    print(f"  操作系统: {platform.system()} {platform.release()}")
    print(f"  工作目录: {os.getcwd()}")
    print()
    
    while True:
        show_menu()
        choice = input("选择 (1-7): ").strip()
        
        if choice == '1':
            if install_dependencies():
                input("\n按Enter继续...")
        
        elif choice == '2':
            start_server()
        
        elif choice == '3':
            print("\n运行测试客户端...")
            try:
                subprocess.run([sys.executable, "test_client.py"])
            except Exception as e:
                print(f"运行失败: {e}")
            input("\n按Enter继续...")
        
        elif choice == '4':
            print("\n运行数据分析工具...")
            try:
                subprocess.run([sys.executable, "data_analyzer.py"])
            except Exception as e:
                print(f"运行失败: {e}")
        
        elif choice == '5':
            print("\n运行系统维护工具...")
            try:
                subprocess.run([sys.executable, "maintenance.py"])
            except Exception as e:
                print(f"运行失败: {e}")
        
        elif choice == '6':
            view_log()
            input("\n按Enter继续...")
        
        elif choice == '7':
            print("\n谢谢使用! 再见!\n")
            break
        
        else:
            print("无效的选项!")

if __name__ == "__main__":
    main()
