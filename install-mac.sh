#!/bin/bash

echo "========================================"
echo "  Installing ChinhSuaOffice for Mac"
echo "========================================"
echo

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
INSTALL_DIR="$HOME/Applications/ChinhSuaOffice"
LAUNCH_AGENTS_DIR="$HOME/Library/LaunchAgents"
PLIST_FILE="com.chinhsuaoffice.plist"

# Create install directory
echo "📁 Tạo thư mục cài đặt..."
mkdir -p "$INSTALL_DIR"

# Copy files
echo "📋 Copy files..."
cp "$SCRIPT_DIR/ChinhSuaOffice" "$INSTALL_DIR/"
cp "$SCRIPT_DIR/config.json" "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/ChinhSuaOffice"

# Create LaunchAgent for autostart
echo "🚀 Cấu hình autostart..."
mkdir -p "$LAUNCH_AGENTS_DIR"

cat > "$LAUNCH_AGENTS_DIR/$PLIST_FILE" << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.chinhsuaoffice</string>
    <key>ProgramArguments</key>
    <array>
        <string>$INSTALL_DIR/ChinhSuaOffice</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <false/>
    <key>StandardOutPath</key>
    <string>$INSTALL_DIR/output.log</string>
    <key>StandardErrorPath</key>
    <string>$INSTALL_DIR/error.log</string>
    <key>WorkingDirectory</key>
    <string>$INSTALL_DIR</string>
</dict>
</plist>
EOF

# Load LaunchAgent
launchctl load "$LAUNCH_AGENTS_DIR/$PLIST_FILE" 2>/dev/null

echo
echo "========================================"
echo "  ✅ Cài đặt thành công!"
echo "========================================"
echo
echo "📁 Thư mục cài đặt: $INSTALL_DIR"
echo "🚀 App sẽ tự động chạy khi đăng nhập"
echo
echo "Để chạy ngay:"
echo "  $INSTALL_DIR/ChinhSuaOffice"
echo
echo "Để gỡ cài đặt:"
echo "  ./uninstall-mac.sh"
echo
