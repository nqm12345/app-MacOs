# 📖 HƯỚNG DẪN CÀI ĐẶT TRÊN MACOS ẢO

## BƯỚC 1: MỞ TERMINAL

1. Nhấn `Cmd + Space` (hoặc click vào biểu tượng kính lúp ở góc trên bên phải)
2. Gõ: `Terminal`
3. Nhấn Enter để mở Terminal

---

## BƯỚC 2: DI CHUYỂN VÀO THƯ MỤC DOWNLOADS

Trong Terminal, gõ lệnh sau và nhấn Enter:

```bash
cd ~/Downloads
```

---

## BƯỚC 3: GIẢI NÉN FILE

Gõ lệnh sau và nhấn Enter:

```bash
tar -xzf ChinhSuaOffice-macos.tar.gz
```

**Kết quả:** Sẽ tạo ra thư mục `macos-app`

---

## BƯỚC 4: DI CHUYỂN VÀO THƯ MỤC ĐÃ GIẢI NÉN

```bash
cd macos-app
```

---

## BƯỚC 5: CÀI ĐẶT APP

Chạy script cài đặt (sẽ hỏi mật khẩu):

```bash
chmod +x install-and-fix.sh
sudo ./install-and-fix.sh
```

**Lưu ý:** 
- Terminal sẽ hỏi mật khẩu của bạn
- Gõ mật khẩu (sẽ không hiện gì khi gõ - bình thường)
- Nhấn Enter

**Script sẽ tự động:**
- ✅ Copy app vào `/Applications`
- ✅ Cấp quyền thực thi
- ✅ Xóa quarantine (macOS chặn)
- ✅ Cấu hình firewall

---

## BƯỚC 6: MỞ APP

Sau khi cài đặt xong, mở app:

```bash
open /Applications/ChinhSuaOffice.app
```

**Hoặc:** Double-click vào `ChinhSuaOffice.app` trong Finder → Applications

---

## BƯỚC 7: KIỂM TRA APP ĐANG CHẠY

Mở Terminal và chạy:

```bash
curl http://localhost:1901/status
```

**Kết quả mong đợi:**
```json
{"status":"ok","running":true}
```

---

## ⚠️ NẾU MACOS CHẶN APP

Nếu macOS vẫn chặn app:

1. **Mở System Settings** (hoặc System Preferences trên macOS cũ)
2. Vào **Privacy & Security**
3. Tìm thông báo về ChinhSuaOffice
4. Click **"Open Anyway"** hoặc **"Allow"**

---

## 📋 TÓM TẮT - COPY PASTE TOÀN BỘ

**Nếu bạn muốn làm nhanh, copy-paste toàn bộ đoạn này vào Terminal:**

```bash
cd ~/Downloads
tar -xzf ChinhSuaOffice-macos.tar.gz
cd macos-app
chmod +x install-and-fix.sh
sudo ./install-and-fix.sh
open /Applications/ChinhSuaOffice.app
curl http://localhost:1901/status
```

---

## ✅ HOÀN TẤT!

Sau khi hoàn thành:
- ✅ App đã được cài đặt tại `/Applications/ChinhSuaOffice.app`
- ✅ Server chạy tại `http://localhost:1901`
- ✅ Bạn có thể sử dụng app để chỉnh sửa Office từ trình duyệt

