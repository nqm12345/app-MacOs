# 📖 HƯỚNG DẪN SỬ DỤNG CHINHSUAOFFICE

## 🚀 CÁCH CHẠY VÀ SỬ DỤNG

### BƯỚC 1: BUILD APP (Nếu chưa có file build)

#### Trên Windows (build cho macOS):
```bash
# Build app bundle cho macOS
build-app.bat

# Hoặc build tất cả platforms
build.bat
```

**Kết quả:** File sẽ nằm trong folder `build/macos-app/`

---

### BƯỚC 2: CHUẨN BỊ TRÊN MACOS

#### 2.1. Copy file lên macOS:
- Copy folder `macos-app` (hoặc file `ChinhSuaOffice-macos.tar.gz`) lên macOS
- Đặt vào thư mục `~/Downloads` hoặc bất kỳ đâu bạn muốn

#### 2.2. Giải nén (nếu là file .tar.gz):
```bash
cd ~/Downloads
tar -xzf ChinhSuaOffice-macos.tar.gz
cd macos-app
```

---

### BƯỚC 3: CÀI ĐẶT APP

#### Chạy script cài đặt:
```bash
cd ~/Downloads/macos-app
chmod +x install-and-fix.sh
sudo ./install-and-fix.sh
```

**Script sẽ tự động:**
- ✅ Cài đặt app vào `/Applications`
- ✅ Cấp quyền thực thi
- ✅ Xóa quarantine (macOS chặn)
- ✅ Cấu hình firewall

---

### BƯỚC 4: CHẠY APP

#### Cách 1: Từ Terminal
```bash
open /Applications/ChinhSuaOffice.app
```

#### Cách 2: Từ Finder
1. Mở **Finder**
2. Vào **Applications**
3. Double-click vào **ChinhSuaOffice.app**

#### Cách 3: Từ Spotlight
1. Nhấn `Cmd + Space`
2. Gõ `ChinhSuaOffice`
3. Nhấn Enter

---

### BƯỚC 5: KIỂM TRA APP ĐANG CHẠY

#### Kiểm tra server:
```bash
curl http://localhost:1901/status
```

**Kết quả mong đợi:**
```json
{"status":"ok","running":true}
```

#### Kiểm tra trong Activity Monitor:
1. Mở **Activity Monitor**
2. Tìm process `ChinhSuaOffice`
3. Nếu thấy = app đang chạy ✅

#### Kiểm tra port:
```bash
lsof -i :1901
```

---

### BƯỚC 6: SỬ DỤNG APP

#### App hoạt động như WebDAV server:
- **URL:** `http://localhost:1901`
- **Port:** `1901` (mặc định, có thể đổi trong `config.json`)

#### Để chỉnh sửa file Office:
1. Mở trình duyệt
2. Truy cập URL có format:
   ```
   http://localhost:1901/files/{id}/{userId}/{objectType}/{objectId}/{editFileId}/{filename}
   ```
3. Office sẽ tự động mở file để chỉnh sửa
4. Sau khi chỉnh sửa, Office sẽ tự động upload lại lên server

#### Xem log realtime:
Mở trình duyệt và truy cập:
```
http://localhost:1901/logs
```

#### Xem trang status:
```
http://localhost:1901/
```

---

### BƯỚC 7: DỪNG APP

#### Cách 1: Từ Activity Monitor
1. Mở **Activity Monitor**
2. Tìm `ChinhSuaOffice`
3. Click **Quit** hoặc **Force Quit**

#### Cách 2: Từ Terminal
```bash
pkill -f ChinhSuaOffice
```

#### Cách 3: Nếu app có cửa sổ
- Click **Quit** trong menu bar hoặc nhấn `Cmd + Q`

---

## ⚙️ CẤU HÌNH

### Chỉnh sửa config.json:
```bash
# Mở file config
nano /Applications/ChinhSuaOffice.app/Contents/MacOS/config.json
```

**Nội dung mẫu:**
```json
{
  "port": 1901,
  "companyApiUrls": [
    "http://localhost:3156",
    "https://administrator.lifetex.vn:316"
  ],
  "apiEndpoint": "/api/files/download"
}
```

**Sau khi sửa:** Khởi động lại app

---

## 🐛 XỬ LÝ LỖI

### macOS chặn app:
1. **System Settings** → **Privacy & Security**
2. Tìm thông báo về ChinhSuaOffice
3. Click **"Open Anyway"** hoặc **"Allow"**

### App không chạy:
```bash
# Kiểm tra quyền
ls -la /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice

# Xóa quarantine lại
sudo xattr -cr /Applications/ChinhSuaOffice.app

# Cấp quyền lại
sudo chmod +x /Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice
```

### Port đã được sử dụng:
- Đổi port trong `config.json`
- Hoặc kill process đang dùng port:
  ```bash
  lsof -ti:1901 | xargs kill -9
  ```

### Server không phản hồi:
- Kiểm tra log: `tail -f /tmp/ChinhSuaOffice.log`
- Hoặc xem log trên web: `http://localhost:1901/logs`

---

## 📋 TÓM TẮT NHANH

### Cài đặt:
```bash
cd ~/Downloads/macos-app
chmod +x install-and-fix.sh
sudo ./install-and-fix.sh
```

### Chạy:
```bash
open /Applications/ChinhSuaOffice.app
```

### Kiểm tra:
```bash
curl http://localhost:1901/status
```

### Dừng:
```bash
pkill -f ChinhSuaOffice
```

---

## 📞 HỖ TRỢ

- **Xem log:** `http://localhost:1901/logs`
- **Status page:** `http://localhost:1901/`
- **Health check:** `http://localhost:1901/status`

