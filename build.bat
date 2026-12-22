@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H windowsgui" -o "احكي.exe" .
if errorlevel 1 (
  echo تعذّر بناء البرنامج. تأكد من تثبيت Go 1.21 أو أحدث.
  echo اضغط أي زر للمتابعة...
  pause >nul
  exit /b 1
)
echo تم إنشاء احكي.exe
echo اضغط أي زر للمتابعة...
pause >nul
