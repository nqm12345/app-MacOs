#!/bin/bash
echo "╔════════════════════════════════════════╗"
echo "║   Gỡ cài đặt ChinhSuaOffice for Mac    ║"
echo "╚════════════════════════════════════════╝"
echo ""

# Stop running app
echo "→ Đang dừng app..."
pkill -f ChinhSuaOffice 2>/dev/null
launchctl unload ~/Library/LaunchAgents/com.lifetex.chinhsuaoffice.plist 2>/dev/null

# Remove LaunchAgent
echo "→ Xóa auto-start..."
rm -f ~/Library/LaunchAgents/com.lifetex.chinhsuaoffice.plist

# Remove app
echo "→ Xóa app..."
rm -rf /Applications/ChinhSuaOffice.app
rm -rf ~/Desktop/ChinhSuaOffice.app

# Remove trusted locations markers
echo "→ Xóa cấu hình Office..."
rm -f ~/Library/Group\ Containers/UBF8T346G9.Office/User\ Content/Trusted\ Locations/ChinhSuaOffice_*.marker

# Remove log file
echo "→ Xóa log..."
rm -f ~/Library/Logs/ChinhSuaOffice.log

# Remove PID file
rm -f ~/.chinhsuaoffice.pid

echo ""
echo "✅ Đã gỡ cài đặt ChinhSuaOffice hoàn tất!"
echo ""
