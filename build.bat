@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H windowsgui" -o QuickTalk.exe .
if errorlevel 1 (
  echo Build failed. Make sure Go 1.21 or newer is installed.
  pause
  exit /b 1
)
echo Built QuickTalk.exe
pause
