@echo off
go build -ldflags "-s -w -H windowsgui" -o 3dprint-tray.exe ./cmd/3dprint-tray
if errorlevel 1 exit /b 1
echo Bygget 3dprint-tray.exe
