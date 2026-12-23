@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H windowsgui" -o "QuickTalk.exe" .
if errorlevel 1 (
  echo Build failed. Make sure Go 1.21 or later is installed.
  echo Press any key to continue...
  pause >nul
  exit /b 1
)
echo Created QuickTalk.exe
echo Press any key to continue...
pause >nul
