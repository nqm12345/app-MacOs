@echo off
echo ========================================
echo   Building ChinhSuaOffice (Go Edition)
echo ========================================
echo.

REM Build for macOS Intel (x64)
echo Building for macOS Intel (x64)...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -o build\macos-intel\ChinhSuaOffice .
copy config.json build\macos-intel\
echo   Done: build\macos-intel\ChinhSuaOffice
echo.

REM Build for macOS Apple Silicon (arm64)
echo Building for macOS Apple Silicon (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -ldflags="-s -w" -o build\macos-arm64\ChinhSuaOffice .
copy config.json build\macos-arm64\
echo   Done: build\macos-arm64\ChinhSuaOffice
echo.

REM Build for Windows (x64)
echo Building for Windows (x64)...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o build\windows-x64\ChinhSuaOffice.exe .
copy config.json build\windows-x64\
echo   Done: build\windows-x64\ChinhSuaOffice.exe
echo.

REM Build for Windows (x86)
echo Building for Windows (x86)...
set GOOS=windows
set GOARCH=386
go build -ldflags="-s -w" -o build\windows-x86\ChinhSuaOffice.exe .
copy config.json build\windows-x86\
echo   Done: build\windows-x86\ChinhSuaOffice.exe
echo.

REM Build for Linux (x64)
echo Building for Linux (x64)...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o build\linux-x64\ChinhSuaOffice .
copy config.json build\linux-x64\
echo   Done: build\linux-x64\ChinhSuaOffice
echo.

echo ========================================
echo   Build complete!
echo ========================================
echo.
echo Output folders:
echo   - build\macos-intel\    (macOS Intel)
echo   - build\macos-arm64\    (macOS M1/M2/M3)
echo   - build\windows-x64\    (Windows 64-bit)
echo   - build\windows-x86\    (Windows 32-bit)
echo   - build\linux-x64\      (Linux 64-bit)
echo.
pause
