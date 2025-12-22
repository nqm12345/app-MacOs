#!/bin/bash
# Launcher script - chạy app trong Terminal để giữ icon trong Dock
APP_DIR="$(cd "$(dirname "$0")" && pwd)"
APP_BIN="$APP_DIR/ChinhSuaOffice.bin"

# Tự động xóa quarantine attribute (Gatekeeper)
xattr -cr "$APP_DIR/.." 2>/dev/null
xattr -cr "$APP_DIR/../.." 2>/dev/null

# Set quyền thực thi
chmod +x "$APP_BIN" 2>/dev/null

# Kiểm tra binary có tồn tại không
if [ ! -f "$APP_BIN" ]; then
    osascript -e 'display notification "Lỗi: Không tìm thấy file app" with title "ChinhSuaOffice"'
    exit 1
fi

# Mở Terminal và chạy app trong đó - Terminal window giữ icon trong Dock
osascript <<EOF
tell application "Terminal"
    activate
    do script "clear && echo '╔════════════════════════════════════════╗' && echo '║     ChinhSuaOffice for Mac v1.0        ║' && echo '║        Đừng đóng cửa sổ này!           ║' && echo '╚════════════════════════════════════════╝' && echo '' && '$APP_BIN'; exit"
end tell
EOF
