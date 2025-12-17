"""
Interactive BSE SFTP Browser

This script allows you to browse the SFTP server interactively
"""

import paramiko
import stat
import os
from datetime import datetime

# SFTP Configuration
SFTP_HOST = "43.228.178.14"
SFTP_PORT = 3313
SFTP_USERNAME = "aspl6405"
SFTP_PASSWORD = "Arham@#2025"

class SFTPBrowser:
    def __init__(self):
        self.sftp = None
        self.ssh = None
        self.current_path = "/"
    
    def connect(self):
        """Connect to SFTP server"""
        try:
            print(f"Connecting to {SFTP_HOST}:{SFTP_PORT}...")
            
            self.ssh = paramiko.SSHClient()
            self.ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            self.ssh.connect(
                hostname=SFTP_HOST,
                port=SFTP_PORT,
                username=SFTP_USERNAME,
                password=SFTP_PASSWORD,
                timeout=30
            )
            
            self.sftp = self.ssh.open_sftp()
            print("✅ Connected successfully!\n")
            return True
        except Exception as e:
            print(f"❌ Connection failed: {e}")
            return False
    
    def list_dir(self, path=None):
        """List directory contents"""
        if path is None:
            path = self.current_path
        
        try:
            print(f"\n📂 {path}")
            print("=" * 100)
            print(f"{'Type':<8} | {'Name':<50} | {'Size':<15} | {'Modified':<20}")
            print("=" * 100)
            
            items = self.sftp.listdir(path)
            folders = []
            files = []
            
            for item in items:
                item_path = f"{path}/{item}" if not path.endswith('/') else f"{path}{item}"
                
                try:
                    item_stat = self.sftp.stat(item_path)
                    
                    if stat.S_ISDIR(item_stat.st_mode):
                        item_type = "FOLDER"
                        icon = "📁"
                        size = "-"
                        folders.append((item, item_stat.st_mtime))
                    else:
                        item_type = "FILE"
                        icon = "📄"
                        size = f"{item_stat.st_size:,} bytes"
                        files.append((item, item_stat.st_mtime))
                    
                    mod_time = datetime.fromtimestamp(item_stat.st_mtime).strftime('%Y-%m-%d %H:%M:%S')
                    print(f"{icon} {item_type:<6} | {item:<50} | {size:<15} | {mod_time}")
                
                except:
                    print(f"⚠️  ERROR   | {item:<50} | {'N/A':<15} | {'N/A':<20}")
            
            print("=" * 100)
            print(f"Total: {len(folders)} folders, {len(files)} files")
            
            return folders, files
        
        except Exception as e:
            print(f"❌ Error listing directory: {e}")
            return [], []
    
    def change_dir(self, new_path):
        """Change current directory"""
        try:
            # Test if directory exists
            self.sftp.listdir(new_path)
            self.current_path = new_path
            print(f"✅ Changed to: {new_path}")
            return True
        except Exception as e:
            print(f"❌ Cannot access directory: {e}")
            return False
    
    def download_file(self, remote_path, local_path=None):
        """Download a file"""
        try:
            if local_path is None:
                local_path = os.path.basename(remote_path)
            
            print(f"📥 Downloading {remote_path}...")
            self.sftp.get(remote_path, local_path)
            
            file_size = os.path.getsize(local_path)
            print(f"✅ Downloaded to {local_path} ({file_size:,} bytes)")
            return True
        except Exception as e:
            print(f"❌ Download failed: {e}")
            return False
    
    def print_help(self):
        """Print help message"""
        print("\nCommands:")
        print("  ls              - List current directory")
        print("  cd <path>       - Change directory")
        print("  cd ..           - Go to parent directory")
        print("  pwd             - Print current directory")
        print("  get <file>      - Download a file")
        print("  tree            - Show directory tree")
        print("  help            - Show this help")
        print("  exit / quit     - Exit the browser")
        print()
    
    def show_tree(self, path=None, depth=0, max_depth=2):
        """Show directory tree"""
        if path is None:
            path = self.current_path
        
        if depth > max_depth:
            return
        
        indent = "  " * depth
        print(f"{indent}📂 {os.path.basename(path) or path}")
        
        try:
            items = self.sftp.listdir(path)
            
            for item in items[:20]:  # Limit items
                item_path = f"{path}/{item}" if not path.endswith('/') else f"{path}{item}"
                
                try:
                    item_stat = self.sftp.stat(item_path)
                    
                    if stat.S_ISDIR(item_stat.st_mode):
                        print(f"{indent}  📁 {item}/")
                        if depth < max_depth:
                            self.show_tree(item_path, depth + 1, max_depth)
                    else:
                        size = item_stat.st_size
                        print(f"{indent}  📄 {item} ({size:,} bytes)")
                except:
                    print(f"{indent}  ⚠️  {item}")
            
            if len(items) > 20:
                print(f"{indent}  ... and {len(items) - 20} more items")
        
        except Exception as e:
            print(f"{indent}  ❌ Error: {e}")
    
    def run(self):
        """Run interactive browser"""
        if not self.connect():
            return
        
        print("Interactive SFTP Browser")
        print("Type 'help' for commands, 'exit' to quit\n")
        
        self.list_dir()
        
        while True:
            try:
                cmd = input(f"\nsftp:{self.current_path}> ").strip()
                
                if not cmd:
                    continue
                
                parts = cmd.split(maxsplit=1)
                command = parts[0].lower()
                arg = parts[1] if len(parts) > 1 else None
                
                if command in ['exit', 'quit', 'q']:
                    break
                
                elif command == 'help' or command == '?':
                    self.print_help()
                
                elif command == 'ls' or command == 'dir':
                    if arg:
                        self.list_dir(arg)
                    else:
                        self.list_dir()
                
                elif command == 'cd':
                    if not arg:
                        print("Usage: cd <path>")
                    elif arg == '..':
                        parent = os.path.dirname(self.current_path.rstrip('/'))
                        if not parent:
                            parent = '/'
                        self.change_dir(parent)
                        self.list_dir()
                    else:
                        # Handle relative and absolute paths
                        if arg.startswith('/'):
                            new_path = arg
                        else:
                            new_path = f"{self.current_path}/{arg}" if not self.current_path.endswith('/') else f"{self.current_path}{arg}"
                        
                        if self.change_dir(new_path):
                            self.list_dir()
                
                elif command == 'pwd':
                    print(self.current_path)
                
                elif command == 'get' or command == 'download':
                    if not arg:
                        print("Usage: get <filename>")
                    else:
                        remote_path = f"{self.current_path}/{arg}" if not self.current_path.endswith('/') else f"{self.current_path}{arg}"
                        self.download_file(remote_path)
                
                elif command == 'tree':
                    self.show_tree()
                
                else:
                    print(f"Unknown command: {command}. Type 'help' for available commands.")
            
            except KeyboardInterrupt:
                print("\nUse 'exit' to quit")
            except EOFError:
                break
            except Exception as e:
                print(f"Error: {e}")
        
        print("\nClosing connection...")
        if self.sftp:
            self.sftp.close()
        if self.ssh:
            self.ssh.close()
        print("Goodbye!")
    
    def close(self):
        """Close connections"""
        if self.sftp:
            self.sftp.close()
        if self.ssh:
            self.ssh.close()

if __name__ == "__main__":
    browser = SFTPBrowser()
    try:
        browser.run()
    except KeyboardInterrupt:
        print("\nInterrupted!")
        browser.close()
    except Exception as e:
        print(f"\nError: {e}")
        browser.close()
