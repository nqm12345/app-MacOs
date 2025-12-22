@echo off
echo ========================================
echo    Build ChinhSuaOffice.app for macOS
echo ========================================
echo.

:: Build for Intel Mac
echo [1/4] Building for macOS Intel...
set GOOS=darwin
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o build\macos-app\ChinhSuaOffice.app\Contents\MacOS\ChinhSuaOffice.bin main.go

:: Create Info.plist
echo [2/4] Creating Info.plist...
mkdir build\macos-app\ChinhSuaOffice.app\Contents\Resources 2>nul

(
echo ^<?xml version="1.0" encoding="UTF-8"?^>
echo ^<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"^>
echo ^<plist version="1.0"^>
echo ^<dict^>
echo     ^<key^>CFBundleExecutable^</key^>
echo     ^<string^>ChinhSuaOffice^</string^>
echo     ^<key^>CFBundleIdentifier^</key^>
echo     ^<string^>com.lifetex.chinhsuaoffice^</string^>
echo     ^<key^>CFBundleName^</key^>
echo     ^<string^>ChinhSuaOffice^</string^>
echo     ^<key^>CFBundleDisplayName^</key^>
echo     ^<string^>Chinh Sua Office^</string^>
echo     ^<key^>CFBundleVersion^</key^>
echo     ^<string^>1.0.0^</string^>
echo     ^<key^>CFBundleShortVersionString^</key^>
echo     ^<string^>1.0.0^</string^>
echo     ^<key^>CFBundlePackageType^</key^>
echo     ^<string^>APPL^</string^>
echo     ^<key^>LSMinimumSystemVersion^</key^>
echo     ^<string^>10.13^</string^>
echo     ^<key^>LSUIElement^</key^>
echo     ^<false/^>
echo     ^<key^>LSBackgroundOnly^</key^>
echo     ^<false/^>
echo     ^<key^>LSApplicationCategoryType^</key^>
echo     ^<string^>public.app-category.productivity^</string^>
echo     ^<key^>CFBundleIconFile^</key^>
echo     ^<string^>AppIcon^</string^>
echo ^</dict^>
echo ^</plist^>
) > build\macos-app\ChinhSuaOffice.app\Contents\Info.plist

:: Create launcher script (tự động xóa quarantine và chạy app)
echo [3/5] Creating launcher script...
copy launcher.sh build\macos-app\ChinhSuaOffice.app\Contents\MacOS\ChinhSuaOffice >nul 2>&1

:: Create PkgInfo
echo [4/5] Creating PkgInfo...
echo APPL????> build\macos-app\ChinhSuaOffice.app\Contents\PkgInfo

:: Copy install-and-fix.sh script
echo [5/6] Copying install-and-fix.sh...
if exist install-and-fix.sh (
    copy install-and-fix.sh build\macos-app\ >nul 2>&1
    echo   ✅ Copied install-and-fix.sh
) else (
    echo   ⚠️  install-and-fix.sh not found, skipping...
)

:: Copy config.json
echo [6/7] Copying config.json...
if exist config.json (
    copy config.json build\macos-app\ChinhSuaOffice.app\Contents\MacOS\ >nul 2>&1
    echo   ✅ Copied config.json
) else (
    echo   ⚠️  config.json not found, skipping...
)

:: Create tar.gz archive
echo [7/7] Creating tar.gz archive...
cd build\macos-app
tar -czf ..\ChinhSuaOffice-macos.tar.gz * 2>nul
if %ERRORLEVEL% EQU 0 (
    cd ..\..
    echo   ✅ Created ChinhSuaOffice-macos.tar.gz
) else (
    cd ..\..
    echo   ⚠️  tar.exe not available, trying PowerShell...
    powershell -Command "Compress-Archive -Path 'build\macos-app\*' -DestinationPath 'build\ChinhSuaOffice-macos.zip' -Force" >nul 2>&1
    if exist build\ChinhSuaOffice-macos.zip (
        echo   ✅ Created ChinhSuaOffice-macos.zip
        echo   ⚠️  Note: Rename to .tar.gz on Mac or extract zip instead
    ) else (
        echo   ⚠️  Failed to create archive
    )
)

echo.
echo ========================================
echo    Build complete!
echo ========================================
echo.
echo Output files:
if exist build\ChinhSuaOffice-macos.tar.gz (
    echo    ✅ build\ChinhSuaOffice-macos.tar.gz  (Ready to use!)
) else if exist build\ChinhSuaOffice-macos.zip (
    echo    ✅ build\ChinhSuaOffice-macos.zip  (Rename to .tar.gz on Mac if needed)
)
echo    📁 build\macos-app\  (Source folder)
echo.
echo To use on Mac:
echo    1. Copy ChinhSuaOffice-macos.tar.gz to Mac
echo    2. Extract: tar -xzf ChinhSuaOffice-macos.tar.gz
echo    3. Install: cd macos-app && chmod +x install-and-fix.sh && sudo ./install-and-fix.sh
echo.
pause
