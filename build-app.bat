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
go build -ldflags="-s -w" -o build\macos-app\ChinhSuaOffice.app\Contents\MacOS\ChinhSuaOffice main.go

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
echo     ^<true/^>
echo     ^<key^>LSApplicationCategoryType^</key^>
echo     ^<string^>public.app-category.productivity^</string^>
echo ^</dict^>
echo ^</plist^>
) > build\macos-app\ChinhSuaOffice.app\Contents\Info.plist

:: Create PkgInfo
echo [3/4] Creating PkgInfo...
echo APPL????> build\macos-app\ChinhSuaOffice.app\Contents\PkgInfo

:: Create install script
echo [4/4] Creating install script...
(
echo #!/bin/bash
echo echo "Installing ChinhSuaOffice..."
echo.
echo # Copy app to Applications
echo cp -R "ChinhSuaOffice.app" /Applications/
echo.
echo # Create LaunchAgent for auto-start
echo mkdir -p ~/Library/LaunchAgents
echo cat ^> ~/Library/LaunchAgents/com.lifetex.chinhsuaoffice.plist ^<^< 'EOF'
echo ^<?xml version="1.0" encoding="UTF-8"?^>
echo ^<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"^>
echo ^<plist version="1.0"^>
echo ^<dict^>
echo     ^<key^>Label^</key^>
echo     ^<string^>com.lifetex.chinhsuaoffice^</string^>
echo     ^<key^>ProgramArguments^</key^>
echo     ^<array^>
echo         ^<string^>/Applications/ChinhSuaOffice.app/Contents/MacOS/ChinhSuaOffice^</string^>
echo     ^</array^>
echo     ^<key^>RunAtLoad^</key^>
echo     ^<true/^>
echo     ^<key^>KeepAlive^</key^>
echo     ^<true/^>
echo ^</dict^>
echo ^</plist^>
echo EOF
echo.
echo # Load LaunchAgent
echo launchctl load ~/Library/LaunchAgents/com.lifetex.chinhsuaoffice.plist
echo.
echo echo "Done! ChinhSuaOffice installed and will auto-start."
echo echo "Opening app now..."
echo open /Applications/ChinhSuaOffice.app
) > build\macos-app\install.sh

echo.
echo ========================================
echo    Build complete!
echo ========================================
echo.
echo Output: build\macos-app\
echo    - ChinhSuaOffice.app  (Mac app bundle)
echo    - install.sh          (Install script)
echo.
echo Copy both files to Mac, then run:
echo    chmod +x install.sh
echo    ./install.sh
echo.
pause
