# ChinhSuaOffice for Mac (Go Edition)

WebDAV server cho phép chỉnh sửa file Office trực tiếp từ trình duyệt.

## Yêu cầu hệ thống

### macOS
- **macOS 10.13 High Sierra** trở lên
- **Office 2016 for Mac** trở lên
- Không cần cài đặt thêm gì

### Windows
- **Windows 7** trở lên (32-bit hoặc 64-bit)
- **Office 2013** trở lên
- Không cần cài đặt thêm gì

## Cài đặt

### macOS

1. Copy file `ChinhSuaOffice` và `config.json` vào thư mục mong muốn
2. Mở Terminal và chạy:
   ```bash
   chmod +x ChinhSuaOffice
   ./ChinhSuaOffice
   ```

### Windows

1. Copy file `ChinhSuaOffice.exe` và `config.json` vào thư mục mong muốn
2. Chạy `ChinhSuaOffice.exe`

## Cấu hình

Chỉnh sửa file `config.json`:

```json
{
  "port": 1901,
  "companyApiUrl": "https://your-server.com",
  "apiEndpoint": "/api/files/download"
}
```

## Build từ source

### Yêu cầu
- Go 1.21 trở lên

### Build tất cả platforms (Windows)
```batch
build.bat
```

### Build thủ công

```bash
# macOS Intel
GOOS=darwin GOARCH=amd64 go build -o ChinhSuaOffice .

# macOS Apple Silicon (M1/M2/M3)
GOOS=darwin GOARCH=arm64 go build -o ChinhSuaOffice .

# Windows 64-bit
GOOS=windows GOARCH=amd64 go build -o ChinhSuaOffice.exe .

# Windows 32-bit
GOOS=windows GOARCH=386 go build -o ChinhSuaOffice.exe .

# Linux 64-bit
GOOS=linux GOARCH=amd64 go build -o ChinhSuaOffice .
```

## Tính năng

- ✅ WebDAV Server đầy đủ (GET, PUT, HEAD, OPTIONS, PROPFIND, LOCK, UNLOCK)
- ✅ CORS headers cho browser
- ✅ Single instance (chỉ chạy 1 lần)
- ✅ SSL/TLS support
- ✅ Logging chi tiết
- ✅ Cross-platform (macOS, Windows, Linux)
- ✅ Không cần cài đặt runtime

## So sánh với bản C#

| Tính năng | C# (.NET) | Go |
|-----------|:---------:|:--:|
| macOS tối thiểu | 10.15 | **10.13** |
| Windows tối thiểu | 7 | 7 |
| Cần runtime | Có (self-contained) | **Không** |
| Kích thước | ~60-80MB | **~10-15MB** |
| Tốc độ | Tốt | **Rất tốt** |

## License

MIT License
