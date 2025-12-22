# HƯỚNG DẪN CÀI ĐẶT CHINHSUAOFFICE TRÊN MACOS
## Từng bước cụ thể - Dễ hiểu nhất

---

## 📥 BƯỚC 1: TẢI VÀ GIẢI NÉN FILE

### 1.1. Tải file về máy
- File cần tải: `ChinhSuaOffice-macos.tar.gz`
- Lưu vào thư mục **Downloads** (hoặc bất kỳ đâu bạn muốn)

### 1.2. Mở Terminal
- Nhấn `Cmd + Space` (hoặc click vào biểu tượng kính lúp ở góc trên bên phải)
- Gõ: `Terminal`
- Nhấn Enter để mở Terminal

### 1.3. Di chuyển vào thư mục Downloads
Trong Terminal, gõ lệnh sau và nhấn Enter:

```bash
cd ~/Downloads
```

### 1.4. Giải nén file
Gõ lệnh sau và nhấn Enter:

```bash
tar -xzf ChinhSuaOffice-macos.tar.gz
```

**Kết quả:** Sẽ tạo ra thư mục `macos-app`

### 1.5. Di chuyển vào thư mục đã giải nén
Gõ lệnh:

```bash
cd macos-app
```

**Kiểm tra:** Gõ `ls` và nhấn Enter, bạn sẽ thấy:
- `ChinhSuaOffice.app`
- `install.sh`
- `install-full.sh`
- `uninstall.sh`
- `README.txt`

---

## 🔧 BƯỚC 2: CÀI ĐẶT APP

### Cách A: Dùng script tự động (KHUYẾN NGHỊ)

#### 2.1. Cấp quyền cho script
Gõ lệnh:

```bash
chmod +x install-full.sh
```

#### 2.2. Chạy script với quyền admin
Gõ lệnh:

```bash
sudo ./install-full.sh
```

**Lưu ý:** 
- Terminal sẽ hỏi mật khẩu của bạn
- Gõ mật khẩu (sẽ không hiện gì khi gõ - bình thường)
- Nhấn Enter

**Script sẽ tự động làm:**
- ✅ Copy app vào `/Applications/`
- ✅ Cấp quyền thực thi
- ✅ Xóa quarantine
- ✅ Cấu hình firewall

---

### Cách B: Cài đặt thủ công (nếu script không chạy)

#### 2.1. Copy app vào Applications
Gõ lệnh:

```bash
sudo cp -R ChinhSuaOffice.app /Applications/
```

Nhập mật khẩu khi được hỏi.

#### 2.2. Cấp quyền thực thi
Gõ từng lệnh sau (mỗi lệnh xong nhấn Enter):

```bash
sudo chmod -R 755 /Applications/ChinhSuaOffice.app
```

```bash
sudo chmod +x /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
```

```bash
sudo chmod +x /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice.bin
```

#### 2.3. Xóa Quarantine (QUAN TRỌNG!)
Gõ lệnh:

```bash
sudo xattr -cr /Applications/ChinhSuaOffice.app
```

#### 2.4. Cấu hình Firewall
Gõ 2 lệnh sau:

```bash
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --add /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
```

```bash
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --unblockapp /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
```

---

## ✅ BƯỚC 3: KIỂM TRA CÀI ĐẶT

### 3.1. Kiểm tra app đã được copy
Gõ lệnh:

```bash
ls -la /Applications/ChinhSuaOffice.app
```

**Kết quả mong đợi:** Hiển thị thông tin thư mục app

### 3.2. Kiểm tra quyền thực thi
Gõ lệnh:

```bash
ls -la /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
```

**Kết quả mong đợi:** Có dấu `x` trong quyền (ví dụ: `-rwxr-xr-x`)

### 3.3. Kiểm tra quarantine đã xóa
Gõ lệnh:

```bash
xattr -l /Applications/ChinhSuaOffice.app
```

**Kết quả mong đợi:** 
- Không có output = ✅ Đã xóa thành công
- Có dòng `com.apple.quarantine` = ❌ Cần xóa lại

---

## 🖱️ BƯỚC 4: CHẠY APP

### Cách 1: Double-click (Dễ nhất)

1. Mở **Finder** (click vào biểu tượng mặt cười ở Dock)
2. Click vào **Applications** ở sidebar bên trái
3. Tìm **ChinhSuaOffice.app**
4. **Double-click** vào app

### Cách 2: Từ Terminal

Gõ lệnh:

```bash
open /Applications/ChinhSuaOffice.app
```

---

## ⚠️ BƯỚC 5: XỬ LÝ NẾU MACOS CHẶN

### Trường hợp 1: Báo "App không thể mở"

**Giải pháp:**

1. **Mở System Settings:**
   - Click vào biểu tượng Apple ở góc trên bên trái
   - Chọn **System Settings** (hoặc System Preferences trên macOS cũ)

2. **Vào Privacy & Security:**
   - Tìm và click vào **Privacy & Security** (hoặc Security & Privacy)

3. **Tìm thông báo:**
   - Scroll xuống phần **Security**
   - Tìm dòng: "ChinhSuaOffice.app was blocked..."
   - Click nút **"Open Anyway"** hoặc **"Allow"**

4. **Thử mở app lại:**
   ```bash
   open /Applications/ChinhSuaOffice.app
   ```

### Trường hợp 2: Vẫn không mở được

**Chạy lại các lệnh sau:**

```bash
# Xóa quarantine lại
sudo xattr -cr /Applications/ChinhSuaOffice.app

# Cấp quyền lại
sudo chmod -R 755 /Applications/ChinhSuaOffice.app
sudo chmod +x /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice

# Mở lại
open /Applications/ChinhSuaOffice.app
```

### Trường hợp 3: Báo lỗi "Permission denied"

**Chạy lệnh:**

```bash
sudo chown -R $(whoami):staff /Applications/ChinhSuaOffice.app
```

---

## 🔍 BƯỚC 6: KIỂM TRA APP ĐANG CHẠY

### 6.1. Kiểm tra process
Gõ lệnh:

```bash
ps aux | grep ChinhSuaOffice
```

**Kết quả mong đợi:** Hiển thị dòng có `ChinhSuaOffice` = App đang chạy

### 6.2. Kiểm tra port 1901
Gõ lệnh:

```bash
lsof -i :1901
```

**Kết quả mong đợi:** Hiển thị thông tin về port đang được sử dụng

### 6.3. Test server
Gõ lệnh:

```bash
curl http://localhost:1901/status
```

**Kết quả mong đợi:** 
```json
{"status":"ok","running":true}
```

---

## 📋 TÓM TẮT - COPY PASTE TOÀN BỘ

**Nếu bạn muốn làm nhanh, copy-paste toàn bộ đoạn này vào Terminal:**

```bash
# Bước 1: Di chuyển và giải nén
cd ~/Downloads
tar -xzf ChinhSuaOffice-macos.tar.gz
cd macos-app

# Bước 2: Cài đặt tự động
chmod +x install-full.sh
sudo ./install-full.sh

# Bước 3: Xóa quarantine (phòng trừ)
sudo xattr -cr /Applications/ChinhSuaOffice.app

# Bước 4: Mở app
open /Applications/ChinhSuaOffice.app

# Bước 5: Kiểm tra
curl http://localhost:1901/status
```

**Nếu vẫn bị chặn, chạy thêm:**

```bash
# Xóa quarantine lại
sudo xattr -cr /Applications/ChinhSuaOffice.app

# Cấp quyền đầy đủ
sudo chmod -R 755 /Applications/ChinhSuaOffice.app
sudo chmod +x /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice

# Firewall
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --add /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
sudo /usr/libexec/ApplicationFirewall/socketfilterfw --unblockapp /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice

# Mở lại
open /Applications/ChinhSuaOffice.app
```

---

## 🆘 GẶP VẤN ĐỀ?

### Lỗi: "command not found"
→ Bạn đang ở sai thư mục. Chạy lại:
```bash
cd ~/Downloads/macos-app
```

### Lỗi: "Permission denied"
→ Cần quyền admin. Thêm `sudo` trước lệnh:
```bash
sudo [lệnh của bạn]
```

### Lỗi: "No such file or directory"
→ File chưa được giải nén. Chạy lại:
```bash
cd ~/Downloads
tar -xzf ChinhSuaOffice-macos.tar.gz
```

### App không mở được
→ Làm theo **BƯỚC 5** ở trên

---

## ✅ HOÀN TẤT!

Sau khi hoàn thành các bước trên:
- ✅ App đã được cài đặt tại `/Applications/ChinhSuaOffice.app`
- ✅ App có thể mở bằng double-click
- ✅ Server chạy trên port 1901
- ✅ Kiểm tra: `curl http://localhost:1901/status`

**Bây giờ bạn có thể sử dụng app bình thường!** 🎉

