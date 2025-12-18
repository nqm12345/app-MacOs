package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"sync"
)

// Config represents the application configuration
type Config struct {
	Port           int      `json:"port"`
	CompanyApiUrl  string   `json:"companyApiUrl"`  // Legacy single URL
	CompanyApiUrls []string `json:"companyApiUrls"` // New: multiple URLs
	ApiEndpoint    string   `json:"apiEndpoint"`
}

// GetApiUrls returns all configured API URLs (supports both old and new format)
func (c *Config) GetApiUrls() []string {
	if len(c.CompanyApiUrls) > 0 {
		return c.CompanyApiUrls
	}
	if c.CompanyApiUrl != "" {
		return []string{c.CompanyApiUrl}
	}
	return []string{}
}

var config Config
var httpClient *http.Client
var pidFile string
var fastestApiUrl string // Cache URL nhanh nhất
var (
	logBuffer []string
	logMu     sync.Mutex
)

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║     ChinhSuaOffice for Mac v1.0        ║")
	fmt.Println("║           (Go Edition)                 ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Println()

	// Get executable directory
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	pidFile = filepath.Join(exeDir, ".pid")
	configFile := filepath.Join(exeDir, "config.json")

	// Check single instance
	if isAlreadyRunning() {
		fmt.Println("⚠️  ChinhSuaOffice đã đang chạy!")
		fmt.Println("   Kiểm tra trong Activity Monitor.")
		os.Exit(1)
	}

	// Write PID file
	writePidFile()

	// Load config
	loadConfig(configFile)

	// Auto-configure Office for Mac
	configureOfficeMac()

	// Setup auto-start (LaunchAgent)
	setupAutoStart()

	// Create HTTP client with TLS skip verify
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	httpClient = &http.Client{
		Transport: tr,
		Timeout:   10 * time.Minute,
	}

	// Setup signal handler for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		shutdown()
	}()

	// Tìm server nhanh nhất khi khởi động
	findFastestServer()

	// Start server
	startServer()
}

func isAlreadyRunning() bool {
	if _, err := os.Stat(pidFile); os.IsNotExist(err) {
		return false
	}

	data, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// On Unix, FindProcess always succeeds, so we need to send signal 0 to check
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func writePidFile() {
	pid := os.Getpid()
	os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0644)
}

func loadConfig(configFile string) {
	// Default config
	config = Config{
		Port:          1901,
		CompanyApiUrl: "https://administrator.lifetex.vn:316",
		ApiEndpoint:   "/api/files/download",
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		logMsg("⚠️  Không tìm thấy config.json, sử dụng cấu hình mặc định")
		return
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		logMsg("⚠️  Lỗi đọc config.json: " + err.Error())
	}

	apiUrls := config.GetApiUrls()
	logMsg(fmt.Sprintf("📋 Config: Port=%d, APIs=%d", config.Port, len(apiUrls)))
	for _, url := range apiUrls {
		logMsg(fmt.Sprintf("   • %s", url))
	}
}

// findFastestServer tìm và cache server nhanh nhất
func findFastestServer() {
	apiUrls := config.GetApiUrls()
	if len(apiUrls) == 0 {
		logMsg("⚠️  Không có API URL nào được cấu hình")
		return
	}

	if len(apiUrls) == 1 {
		fastestApiUrl = apiUrls[0]
		logMsg(fmt.Sprintf("🌐 Sử dụng server: %s", fastestApiUrl))
		return
	}

	logMsg("🔍 Đang tìm server nhanh nhất...")

	type result struct {
		url     string
		latency time.Duration
		err     error
	}

	results := make(chan result, len(apiUrls))

	// Test tất cả servers song song
	for _, url := range apiUrls {
		go func(testUrl string) {
			start := time.Now()
			testEndpoint := testUrl + "/api/ping"
			
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Get(testEndpoint)
			
			if err != nil {
				results <- result{url: testUrl, err: err}
				return
			}
			resp.Body.Close()
			
			results <- result{url: testUrl, latency: time.Since(start)}
		}(url)
	}

	// Chờ kết quả (tối đa 3 giây)
	timeout := time.After(3 * time.Second)
	var fastest result
	fastest.latency = time.Hour // Giá trị lớn để so sánh

	for i := 0; i < len(apiUrls); i++ {
		select {
		case r := <-results:
			if r.err == nil && r.latency < fastest.latency {
				fastest = r
			}
		case <-timeout:
			break
		}
	}

	if fastest.url != "" {
		fastestApiUrl = fastest.url
		logMsg(fmt.Sprintf("   ✅ Server nhanh nhất: %s (%v)", fastestApiUrl, fastest.latency))
	} else {
		fastestApiUrl = apiUrls[0]
		logMsg(fmt.Sprintf("   ⚠️  Dùng mặc định: %s", fastestApiUrl))
	}
}

// configureOfficeMac tự động cấu hình Trusted Locations cho Office for Mac
func configureOfficeMac() {
	logMsg("🔧 Cấu hình Office for Mac...")

	homeDir, err := os.UserHomeDir()
	if err != nil {
		logMsg("   ⚠️  Không thể lấy home directory")
		return
	}

	// Office for Mac trusted locations directory
	trustedDir := filepath.Join(homeDir, "Library", "Group Containers", "UBF8T346G9.Office", "User Content", "Trusted Locations")

	// Tạo thư mục nếu chưa có
	if err := os.MkdirAll(trustedDir, 0755); err != nil {
		logMsg("   ⚠️  Không thể tạo thư mục Trusted Locations")
		return
	}

	// Các URL cần trust
	trustedUrls := []string{
		fmt.Sprintf("http://localhost:%d", config.Port),
		fmt.Sprintf("http://127.0.0.1:%d", config.Port),
		"https://lifeoffice-tcsg.lifetex.vn",
		"https://lifeoffice-tcsg.lifetex.vn:316",
		"https://vps-tcsg.lifetex.vn:316",
		config.CompanyApiUrl,
	}

	// Tạo marker file cho mỗi trusted location
	for i, url := range trustedUrls {
		markerFile := filepath.Join(trustedDir, fmt.Sprintf("ChinhSuaOffice_%d.marker", i))
		content := fmt.Sprintf("TrustedLocation=%s\nAddedBy=ChinhSuaOffice\n", url)
		if err := os.WriteFile(markerFile, []byte(content), 0644); err == nil {
			logMsg(fmt.Sprintf("   ✅ Đã thêm trusted: %s", url))
		}
	}

	// Tạo file plist để cấu hình Office preferences
	prefsDir := filepath.Join(homeDir, "Library", "Preferences")
	officePlist := filepath.Join(prefsDir, "com.microsoft.office.plist")

	// Nội dung plist để tắt các cảnh báo
	plistContent := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>SendAllTelemetryEnabled</key>
	<false/>
	<key>DisableResumeAssistant</key>
	<true/>
</dict>
</plist>`

	if _, err := os.Stat(officePlist); os.IsNotExist(err) {
		os.WriteFile(officePlist, []byte(plistContent), 0644)
	}

	logMsg("   ✅ Cấu hình Office hoàn tất")
}

// setupAutoStart tạo LaunchAgent để app tự động chạy khi khởi động Mac
func setupAutoStart() {
	logMsg("🔧 Thiết lập auto-start...")

	homeDir, err := os.UserHomeDir()
	if err != nil {
		logMsg("   ⚠️  Không thể lấy home directory")
		return
	}

	// LaunchAgents directory
	launchDir := filepath.Join(homeDir, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchDir, 0755); err != nil {
		logMsg("   ⚠️  Không thể tạo thư mục LaunchAgents")
		return
	}

	// Get executable path
	exePath, err := os.Executable()
	if err != nil {
		logMsg("   ⚠️  Không thể lấy đường dẫn app")
		return
	}

	// LaunchAgent plist
	plistPath := filepath.Join(launchDir, "com.lifetex.chinhsuaoffice.plist")

	// Check if already exists
	if _, err := os.Stat(plistPath); err == nil {
		logMsg("   ✅ Auto-start đã được cấu hình")
		return
	}

	plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.lifetex.chinhsuaoffice</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>StandardOutPath</key>
	<string>%s/Library/Logs/ChinhSuaOffice.log</string>
	<key>StandardErrorPath</key>
	<string>%s/Library/Logs/ChinhSuaOffice.log</string>
</dict>
</plist>`, exePath, homeDir, homeDir)

	if err := os.WriteFile(plistPath, []byte(plistContent), 0644); err != nil {
		logMsg("   ⚠️  Không thể tạo LaunchAgent: " + err.Error())
		return
	}

	logMsg("   ✅ Auto-start đã được thiết lập")
	logMsg("   📌 App sẽ tự động chạy khi khởi động Mac")
}

func startServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest)

	// Bind to 0.0.0.0 to accept connections from both localhost and 127.0.0.1
	addr := fmt.Sprintf(":%d", config.Port)

	logMsg(fmt.Sprintf("✅ WebDAV Server đang chạy tại:"))
	logMsg(fmt.Sprintf("   http://localhost:%d/", config.Port))
	logMsg(fmt.Sprintf("   http://127.0.0.1:%d/", config.Port))
	fmt.Println()
	logMsg("📌 Nhấn Ctrl+C để thoát")
	fmt.Println()

	// Start server
	if err := http.ListenAndServe(addr, mux); err != nil {
		logMsg("❌ Lỗi server: " + err.Error())
	}
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	// Get origin from request (required for Private Network Access)
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = "*"
	}

	// Add CORS + WebDAV headers for ALL responses
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, HEAD, OPTIONS, PROPFIND, LOCK, UNLOCK")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Private-Network", "true")
	w.Header().Set("Access-Control-Expose-Headers", "*")
	w.Header().Set("DAV", "1, 2")
	w.Header().Set("MS-Author-Via", "DAV")
	w.Header().Set("Allow", "GET, PUT, HEAD, OPTIONS, PROPFIND, LOCK, UNLOCK")

	method := r.Method
	path := r.URL.Path

	logMsg(fmt.Sprintf("📥 [%s] %s", method, path))

	// Handle OPTIONS (preflight) for ALL paths
	if method == "OPTIONS" {
		handleOptions(w)
		return
	}

	// Handle PROPFIND/OPTIONS cho thư mục /files
	if path == "/files" || path == "/files/" {
		if method == "PROPFIND" {
			handleDirectoryPropfind(w)
			return
		}
		if method == "OPTIONS" {
			handleOptions(w)
			return
		}
	}

	// Quick status endpoints
	if path == "/status" || path == "/ping" || path == "/health" {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","running":true}`))
		return
	}

	// Handle /files/ path
	if strings.HasPrefix(path, "/files/") {
		handleFiles(w, r, path[7:]) // Remove "/files/" prefix
		return
	}

	// Status page
	if path == "/" || path == "" {
		handleStatus(w)
		return
	}

	// Logs page
	if path == "/logs" {
		handleLogs(w)
		return
	}

	http.NotFound(w, r)
}

func handleFiles(w http.ResponseWriter, r *http.Request, path string) {
	// Parse path: id/userId/objectType/objectId/editFileId/filename
	parts := splitWithLimit(path, '/', 6)
	if len(parts) < 1 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	id := parts[0]
	userId := getOrDefault(parts, 1, "")
	objectType := getOrDefault(parts, 2, "")
	objectId := getOrDefault(parts, 3, "")
	editFileId := getOrDefault(parts, 4, "")
	filename := getOrDefault(parts, 5, "document.docx")

	// URL decode filename
	if decoded, err := url.PathUnescape(filename); err == nil {
		filename = decoded
	}

	switch r.Method {
	case "GET":
		handleGet(w, id, userId, objectType, objectId, editFileId, filename)
	case "PUT":
		handlePut(w, r, id, userId, objectType, objectId, editFileId, filename)
	case "HEAD":
		handleHead(w, id, userId, objectType, objectId, editFileId, filename)
	case "OPTIONS":
		handleOptions(w)
	case "PROPFIND":
		handlePropfind(w, r.URL.Path, filename)
	case "LOCK":
		handleLock(w)
	case "UNLOCK":
		handleUnlock(w)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func handleGet(w http.ResponseWriter, id, userId, objectType, objectId, editFileId, filename string) {
	apiUrl := buildApiUrl(id, userId, objectType, objectId, editFileId, filename)
	logMsg(fmt.Sprintf("   → GET từ API: %s", apiUrl))

	startTime := time.Now()

	resp, err := httpClient.Get(apiUrl)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi API: %s", err.Error()))
		http.Error(w, "API Error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi đọc response: %s", err.Error()))
		http.Error(w, "Read Error", http.StatusInternalServerError)
		return
	}

	elapsed := time.Since(startTime)
	logMsg(fmt.Sprintf("   ✅ Nhận %d bytes trong %v (status %d)", len(body), elapsed, resp.StatusCode))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logMsg(fmt.Sprintf("   ⚠️  API trả về lỗi %d, chuyển tiếp cho client", resp.StatusCode))
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
		return
	}

	// Set response headers
	w.Header().Set("Content-Type", getMimeType(filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "no-cache")
	
	// Encode filename UTF-8 cho tiếng Việt (RFC 5987)
	ext := filepath.Ext(filename)
	safeFilename := url.QueryEscape(filename)
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=\"document%s\"; filename*=UTF-8''%s", ext, safeFilename))

	w.Write(body)
}

func handlePut(w http.ResponseWriter, r *http.Request, id, userId, objectType, objectId, editFileId, filename string) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi đọc request: %s", err.Error()))
		http.Error(w, "Read Error", http.StatusInternalServerError)
		return
	}

	logMsg(fmt.Sprintf("   📤 Nhận %d bytes từ Office", len(body)))

	apiUrl := buildApiUrl(id, userId, objectType, objectId, editFileId, filename)
	logMsg("   → PUT lên API...")

	// Create multipart form với UTF-8 filename
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	
	// Encode filename UTF-8 cho tiếng Việt
	encodedFilename := url.QueryEscape(filename)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"; filename*=UTF-8''%s`, filename, encodedFilename))
	h.Set("Content-Type", getMimeType(filename))
	
	part, err := writer.CreatePart(h)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi tạo form: %s", err.Error()))
		http.Error(w, "Form Error", http.StatusInternalServerError)
		return
	}
	part.Write(body)
	writer.Close()

	req, err := http.NewRequest("PUT", apiUrl, &buf)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi tạo request: %s", err.Error()))
		http.Error(w, "Request Error", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi API: %s", err.Error()))
		http.Error(w, "API Error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		logMsg(fmt.Sprintf("   ✅ Upload thành công (status %d, %d bytes phản hồi)", resp.StatusCode, len(respBody)))
	} else {
		snippet := string(respBody)
		if len(snippet) > 200 {
			snippet = snippet[:200] + "... (truncated)"
		}
		logMsg(fmt.Sprintf("   ❌ Upload thất bại: %d, body: %s", resp.StatusCode, snippet))
	}

	w.WriteHeader(resp.StatusCode)
	if len(respBody) > 0 {
		w.Write(respBody)
	} else {
		w.Write([]byte("OK"))
	}
}

func handleHead(w http.ResponseWriter, id, userId, objectType, objectId, editFileId, filename string) {
	apiUrl := buildApiUrl(id, userId, objectType, objectId, editFileId, filename)
	logMsg(fmt.Sprintf("   → HEAD từ API: %s", apiUrl))

	req, err := http.NewRequest("HEAD", apiUrl, nil)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi tạo HEAD request: %s", err.Error()))
		http.Error(w, "Request Error", http.StatusInternalServerError)
		return
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		logMsg(fmt.Sprintf("   ❌ Lỗi API (HEAD): %s", err.Error()))
		http.Error(w, "API Error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	logMsg(fmt.Sprintf("   ↩️  HEAD status %d, Content-Length=%d", resp.StatusCode, resp.ContentLength))

	w.Header().Set("Content-Type", getMimeType(filename))
	w.Header().Set("Accept-Ranges", "bytes")
	if resp.ContentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	}
	w.WriteHeader(resp.StatusCode)
}

func handleOptions(w http.ResponseWriter) {
	w.Header().Set("Allow", "OPTIONS, GET, HEAD, PUT, PROPFIND, LOCK, UNLOCK")
	w.Header().Set("DAV", "1, 2")
	w.Header().Set("MS-Author-Via", "DAV")
	w.Header().Set("Access-Control-Max-Age", "86400")
	// Important for Private Network Access preflight
	w.Header().Set("Access-Control-Allow-Private-Network", "true")
	// Một số bản Office kén 204, trả 200 + Content-Length:0
	w.Header().Set("Content-Length", "0")
	w.WriteHeader(http.StatusOK)
}

func handlePropfind(w http.ResponseWriter, path, filename string) {
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:">
  <D:response>
    <D:href>%s</D:href>
    <D:propstat>
      <D:prop>
        <D:displayname>%s</D:displayname>
        <D:getcontenttype>%s</D:getcontenttype>
        <D:resourcetype/>
        <D:supportedlock>
          <D:lockentry>
            <D:lockscope><D:exclusive/></D:lockscope>
            <D:locktype><D:write/></D:locktype>
          </D:lockentry>
        </D:supportedlock>
      </D:prop>
      <D:status>HTTP/1.1 200 OK</D:status>
    </D:propstat>
  </D:response>
</D:multistatus>`, path, filename, getMimeType(filename))

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(207) // Multi-Status
	w.Write([]byte(xml))
}

func handleDirectoryPropfind(w http.ResponseWriter) {
	xml := `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:">
  <D:response>
    <D:href>/files/</D:href>
    <D:propstat>
      <D:prop>
        <D:displayname>files</D:displayname>
        <D:resourcetype><D:collection/></D:resourcetype>
        <D:supportedlock>
          <D:lockentry>
            <D:lockscope><D:exclusive/></D:lockscope>
            <D:locktype><D:write/></D:locktype>
          </D:lockentry>
        </D:supportedlock>
      </D:prop>
      <D:status>HTTP/1.1 200 OK</D:status>
    </D:propstat>
  </D:response>
</D:multistatus>`

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(207)
	w.Write([]byte(xml))
}

func handleLock(w http.ResponseWriter) {
	lockToken := fmt.Sprintf("%d", time.Now().UnixNano())
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<D:prop xmlns:D="DAV:">
  <D:lockdiscovery>
    <D:activelock>
      <D:locktype><D:write/></D:locktype>
      <D:lockscope><D:exclusive/></D:lockscope>
      <D:depth>0</D:depth>
      <D:timeout>Second-3600</D:timeout>
      <D:locktoken><D:href>urn:uuid:%s</D:href></D:locktoken>
    </D:activelock>
  </D:lockdiscovery>
</D:prop>`, lockToken)

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Lock-Token", fmt.Sprintf("<urn:uuid:%s>", lockToken))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(xml))
}

func handleUnlock(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func handleStatus(w http.ResponseWriter) {
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>ChinhSuaOffice</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, sans-serif; padding: 40px; background: #f5f5f7; }
        .container { max-width: 600px; margin: 0 auto; background: white; padding: 40px; border-radius: 12px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { color: #1d1d1f; }
        .status { color: #34c759; font-size: 24px; }
        .info { color: #86868b; margin-top: 20px; }
        .links { margin-top: 24px; }
        a { color: #007aff; text-decoration: none; }
        a:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <div class="container">
        <h1>ChinhSuaOffice for Mac</h1>
        <p class="status">✅ Server đang chạy</p>
        <div class="info">
            <p><strong>Port:</strong> %d</p>
            <p><strong>API:</strong> %s</p>
            <p><strong>Version:</strong> 1.0 (Go Edition)</p>
        </div>
        <div class="links">
            <p><a href="/logs" target="_blank">Xem log realtime</a></p>
        </div>
    </div>
</body>
</html>`, config.Port, config.CompanyApiUrl)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func handleLogs(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := `<!DOCTYPE html>
<html>
<head>
<title>ChinhSuaOffice Logs</title>
<style>
body { font-family: SFMono-Regular, Consolas, monospace; background: #0b0c10; color: #e5e5e5; padding: 24px; }
.wrap { max-width: 960px; margin: 0 auto; }
h1 { color: #61dafb; }
pre { background: #1f2833; padding: 16px; border-radius: 8px; overflow-x: auto; white-space: pre-wrap; word-break: break-word; }
.hint { color: #9baec8; margin-bottom: 12px; }
</style>
</head>
<body>
<div class="wrap">
  <h1>ChinhSuaOffice Logs</h1>
  <div class="hint">Nhật ký gần nhất (tối đa 500 dòng). Làm mới trang để cập nhật.</div>
  <pre>%s</pre>
</div>
</body>
</html>`
	logs := getRecentLogs()
	fmt.Fprintf(w, html, logs)
}

func buildApiUrl(id, userId, objectType, objectId, editFileId, filename string) string {
	// Dùng server đã cache (nhanh nhất)
	baseUrl := fastestApiUrl
	if baseUrl == "" {
		apiUrls := config.GetApiUrls()
		if len(apiUrls) > 0 {
			baseUrl = apiUrls[0]
		}
	}
	return fmt.Sprintf("%s%s/%s/%s/%s/%s/%s/%s",
		baseUrl,
		config.ApiEndpoint,
		id, userId, objectType, objectId, editFileId,
		url.PathEscape(filename))
}

func getMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	mimeTypes := map[string]string{
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".doc":  "application/msword",
		".docm": "application/vnd.ms-word.document.macroEnabled.12",
		".rtf":  "application/rtf",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".xls":  "application/vnd.ms-excel",
		".xlsm": "application/vnd.ms-excel.sheet.macroEnabled.12",
		".csv":  "text/csv",
		".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		".ppt":  "application/vnd.ms-powerpoint",
		".pptm": "application/vnd.ms-powerpoint.presentation.macroEnabled.12",
		".vsdx": "application/vnd.ms-visio.drawing",
		".vsd":  "application/vnd.visio",
		".mpp":  "application/vnd.ms-project",
	}

	if mimeType, ok := mimeTypes[ext]; ok {
		return mimeType
	}

	// Try system mime type
	if mimeType := mime.TypeByExtension(ext); mimeType != "" {
		return mimeType
	}

	return "application/octet-stream"
}

func splitWithLimit(s string, sep rune, limit int) []string {
	parts := strings.Split(s, string(sep))
	if len(parts) <= limit {
		return parts
	}

	result := make([]string, limit)
	for i := 0; i < limit-1; i++ {
		result[i] = parts[i]
	}
	result[limit-1] = strings.Join(parts[limit-1:], string(sep))
	return result
}

func getOrDefault(parts []string, index int, defaultValue string) string {
	if index < len(parts) {
		return parts[index]
	}
	return defaultValue
}

func logMsg(msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s", timestamp, msg)

	// Ghi log ra console
	log.Println(entry)

	// Lưu vào bộ nhớ để hiển thị trên /logs
	logMu.Lock()
	defer logMu.Unlock()
	const maxLogs = 500
	logBuffer = append(logBuffer, entry)
	if len(logBuffer) > maxLogs {
		// giữ lại 500 dòng cuối
		logBuffer = logBuffer[len(logBuffer)-maxLogs:]
	}
}

func getRecentLogs() string {
	logMu.Lock()
	defer logMu.Unlock()
	return strings.Join(logBuffer, "\n")
}

func shutdown() {
	fmt.Println()
	logMsg("🛑 Đang tắt...")

	// Remove PID file
	os.Remove(pidFile)

	os.Exit(0)
}
