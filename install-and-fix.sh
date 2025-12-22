#!/bin/bash

echo "╔════════════════════════════════════════╗"
echo "║  CÀI ĐẶT & FIX CHINHSUAOFFICE         ║"
echo "║  (Cấp quyền + Xóa macOS chặn)         ║"
echo "╚════════════════════════════════════════╝"
echo

# Kiểm tra quyền admin
if [ "$EUID" -ne 0 ]; then 
    echo "⚠️  Cần quyền admin để cài đặt"
    echo "   Chạy: sudo ./install-and-fix.sh"
    exit 1
fi

APP_PATH="/Applications/ChinhSuaOffice.app"
BIN_PATH="$APP_PATH/Contents/MacOS/ChinhSuaOffice"
BIN_PATH2="$APP_PATH/Contents/MacOS/ChinhSuaOffice.bin"

# ========================================
# BƯỚC 1: CÀI ĐẶT APP
# ========================================
echo "📁 Bước 1: Cài đặt app vào Applications..."

if [ -d "ChinhSuaOffice.app" ]; then
    cp -R "ChinhSuaOffice.app" /Applications/
    echo "   ✅ Đã copy app vào /Applications"
else
    echo "   ❌ Không tìm thấy ChinhSuaOffice.app"
    echo "   → Đảm bảo bạn đang ở đúng thư mục chứa ChinhSuaOffice.app"
    exit 1
fi

# ========================================
# BƯỚC 2: CẤP QUYỀN THỰC THI
# ========================================
echo ""
echo "🔐 Bước 2: Cấp quyền thực thi..."

# Cấp quyền cho app bundle
chmod -R 755 "$APP_PATH"
echo "   ✅ Đã cấp quyền cho app bundle"

# Cấp quyền cho binary chính
if [ -f "$BIN_PATH" ]; then
    chmod +x "$BIN_PATH"
    echo "   ✅ Đã cấp quyền cho ChinhSuaOffice"
fi

# Cấp quyền cho binary phụ (nếu có)
if [ -f "$BIN_PATH2" ]; then
    chmod +x "$BIN_PATH2"
    echo "   ✅ Đã cấp quyền cho ChinhSuaOffice.bin"
fi

# Cấp quyền cho toàn bộ thư mục MacOS
chmod -R +x "$APP_PATH/Contents/MacOS/" 2>/dev/null

# ========================================
# BƯỚC 3: XÓA QUARANTINE (macOS CHẶN)
# ========================================
echo ""
echo "🔓 Bước 3: Xóa quarantine attribute (macOS chặn)..."
xattr -cr "$APP_PATH" 2>/dev/null
xattr -d com.apple.quarantine "$APP_PATH" 2>/dev/null
echo "   ✅ Đã xóa quarantine"

# ========================================
# BƯỚC 4: CẤU HÌNH FIREWALL
# ========================================
echo ""
echo "🌐 Bước 4: Cấu hình firewall..."

if [ -f "$BIN_PATH" ]; then
    /usr/libexec/ApplicationFirewall/socketfilterfw --add "$BIN_PATH" 2>/dev/null
    /usr/libexec/ApplicationFirewall/socketfilterfw --unblockapp "$BIN_PATH" 2>/dev/null
    echo "   ✅ Đã cấu hình firewall"
else
    echo "   ⚠️  Không tìm thấy binary để cấu hình firewall"
fi

# ========================================
# HOÀN TẤT
# ========================================
echo ""
echo "╔════════════════════════════════════════╗"
echo "║  ✅ HOÀN TẤT!                          ║"
echo "╚════════════════════════════════════════╝"
echo ""
echo "📌 App đã được cài đặt tại: $APP_PATH"
echo ""
echo "🚀 Để chạy app:"
echo "   open /Applications/ChinhSuaOffice.app"
echo ""
echo "⚠️  NẾU MACOS VẪN CHẶN:"
echo "   System Settings → Privacy & Security → Click 'Open Anyway'"
echo ""
