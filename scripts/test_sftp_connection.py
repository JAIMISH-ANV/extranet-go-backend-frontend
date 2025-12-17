"""
BSE SFTP Connection Test Script

This script tests the SFTP connection to BSE and lists files/folders.
Based on the working Python implementation.

Configuration from config.ini:
HOSTNAME = 43.228.178.14
PORT = 3313
USERNAME = aspl6405
PASSWORD = Arham@#2025
"""

import paramiko
import stat
import json
from datetime import datetime

# SFTP Configuration
SFTP_HOST = "43.228.178.14"
SFTP_PORT = 3313
SFTP_USERNAME = "aspl6405"
SFTP_PASSWORD = "Arham@#2025"

def connect_sftp():
    """
    Establish SFTP connection
    """
    try:
        print(f"Connecting to SFTP server: {SFTP_HOST}:{SFTP_PORT}")
        print(f"Username: {SFTP_USERNAME}")
        
        # Create SSH client
        ssh_client = paramiko.SSHClient()
        ssh_client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        
        # Connect to the SFTP server
        ssh_client.connect(
            hostname=SFTP_HOST,
            port=SFTP_PORT,
            username=SFTP_USERNAME,
            password=SFTP_PASSWORD,
            timeout=30
        )
        
        # Open SFTP session
        sftp_client = ssh_client.open_sftp()
        print("✅ Successfully connected to SFTP server\n")
        
        return sftp_client, ssh_client
    
    except Exception as e:
        print(f"❌ Failed to connect to SFTP server: {e}")
        return None, None

def list_files_and_folders(sftp, directory):
    """
    List files and folders in a directory
    """
    try:
        print(f"📁 Listing contents of: {directory}")
        print("=" * 80)
        
        items = sftp.listdir(directory)
        files_and_folders = []
        
        for item in items:
            item_path = f"{directory}/{item}" if not directory.endswith('/') else f"{directory}{item}"
            
            try:
                item_stat = sftp.stat(item_path)
                
                # Determine if item is a folder or file
                if stat.S_ISDIR(item_stat.st_mode):
                    item_type = "folder"
                    icon = "📁"
                    size = 0
                else:
                    item_type = "file"
                    icon = "📄"
                    size = item_stat.st_size
                
                # Get modification time
                mod_time = datetime.fromtimestamp(item_stat.st_mtime).strftime('%Y-%m-%d %H:%M:%S')
                
                file_info = {
                    "name": item,
                    "type": item_type,
                    "is_download": False,
                    "size": size,
                    "modified": mod_time
                }
                
                files_and_folders.append(file_info)
                
                # Print formatted output
                size_str = f"{size:,} bytes" if size > 0 else "-"
                print(f"{icon} {item_type.upper():8} | {item:50} | {size_str:20} | {mod_time}")
                
            except Exception as e:
                print(f"⚠️  Error getting stats for {item}: {e}")
        
        print("=" * 80)
        print(f"Total items: {len(files_and_folders)}")
        print(f"Folders: {sum(1 for x in files_and_folders if x['type'] == 'folder')}")
        print(f"Files: {sum(1 for x in files_and_folders if x['type'] == 'file')}")
        print()
        
        return files_and_folders
    
    except FileNotFoundError:
        print(f"❌ Directory {directory} not found")
        return []
    except Exception as e:
        print(f"❌ Error listing directory {directory}: {e}")
        return []

def test_download(sftp, remote_path, local_path):
    """
    Test downloading a file
    """
    try:
        print(f"📥 Downloading: {remote_path}")
        print(f"   To: {local_path}")
        
        sftp.get(remote_path, local_path)
        
        import os
        file_size = os.path.getsize(local_path)
        print(f"✅ Downloaded successfully! Size: {file_size:,} bytes")
        
        return True
    except Exception as e:
        print(f"❌ Download failed: {e}")
        return False

def explore_directory(sftp, directory, depth=0, max_depth=2):
    """
    Recursively explore directory structure
    """
    if depth > max_depth:
        return
    
    indent = "  " * depth
    print(f"{indent}📂 {directory}")
    
    try:
        items = sftp.listdir(directory)
        
        for item in items[:10]:  # Limit to first 10 items per directory
            item_path = f"{directory}/{item}" if not directory.endswith('/') else f"{directory}{item}"
            
            try:
                item_stat = sftp.stat(item_path)
                
                if stat.S_ISDIR(item_stat.st_mode):
                    print(f"{indent}  📁 {item}/")
                    if depth < max_depth:
                        explore_directory(sftp, item_path, depth + 1, max_depth)
                else:
                    size = item_stat.st_size
                    print(f"{indent}  📄 {item} ({size:,} bytes)")
            except:
                print(f"{indent}  ⚠️  {item} (access denied)")
        
        if len(items) > 10:
            print(f"{indent}  ... and {len(items) - 10} more items")
    
    except Exception as e:
        print(f"{indent}  ❌ Error: {e}")

def main():
    """
    Main test function
    """
    print("=" * 80)
    print("BSE SFTP CONNECTION TEST")
    print("=" * 80)
    print()
    
    # Connect to SFTP
    sftp_client, ssh_client = connect_sftp()
    
    if not sftp_client:
        print("Cannot proceed without SFTP connection")
        return
    
    try:
        # Test 1: Get current working directory
        print("🔍 Test 1: Get current working directory")
        try:
            cwd = sftp_client.getcwd()
            print(f"Current directory: {cwd if cwd else '/'}")
        except:
            print("Current directory: / (root)")
        print()
        
        # Test 2: List root directory
        print("🔍 Test 2: List root directory contents")
        root_contents = list_files_and_folders(sftp_client, "/")
        print()
        
        # Test 3: Explore directory structure
        print("🔍 Test 3: Explore directory structure (2 levels deep)")
        explore_directory(sftp_client, "/", depth=0, max_depth=1)
        print()
        
        # Test 4: Try common BSE directories
        print("🔍 Test 4: Try common BSE directories")
        common_dirs = [
            "/",
            "/DATA",
            "/data",
            "/download",
            "/DOWNLOAD",
            "/outgoing",
            "/OUTGOING",
            "/reports",
            "/REPORTS"
        ]
        
        for test_dir in common_dirs:
            try:
                items = sftp_client.listdir(test_dir)
                print(f"✅ {test_dir} - Accessible ({len(items)} items)")
            except:
                print(f"❌ {test_dir} - Not accessible")
        print()
        
        # Save results to JSON
        print("💾 Saving results to JSON file...")
        results = {
            "connection": {
                "host": SFTP_HOST,
                "port": SFTP_PORT,
                "username": SFTP_USERNAME,
                "status": "connected"
            },
            "root_contents": root_contents,
            "timestamp": datetime.now().isoformat()
        }
        
        with open("sftp_test_results.json", "w") as f:
            json.dump(results, f, indent=2)
        
        print("✅ Results saved to sftp_test_results.json")
        
    except Exception as e:
        print(f"❌ Error during tests: {e}")
        import traceback
        traceback.print_exc()
    
    finally:
        # Close connections
        print("\n🔒 Closing SFTP connection...")
        if sftp_client:
            sftp_client.close()
        if ssh_client:
            ssh_client.close()
        print("✅ Connection closed")

if __name__ == "__main__":
    main()
