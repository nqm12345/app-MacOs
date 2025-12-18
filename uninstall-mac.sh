#!/bin/bash

echo "========================================"
echo "  Uninstalling ChinhSuaOffice for Mac"
echo "========================================"
echo

INSTALL_DIR="$HOME/Applications/ChinhSuaOffice"
LAUNCH_AGENTS_DIR="$HOME/Library/LaunchAgents"
PLIST_FILE="com.chinhsuaoffice.plist"

# Stop app if running
echo "🛑 Dừng app..."
launchctl unload "$LAUNCH_AGENTS_DIR/$PLIST_FILE" 2>/dev/null
pkill -f ChinhSuaOffice 2>/dev/null

# Remove LaunchAgent
echo "🗑️  Xóa autostart..."
rm -f "$LAUNCH_AGENTS_DIR/$PLIST_FILE"

# Remove install directory
echo "🗑️  Xóa thư mục cài đặt..."
rm -rf "$INSTALL_DIR"

echo
echo "========================================"
echo "  ✅ Gỡ cài đặt thành công!"
echo "========================================"
echo
