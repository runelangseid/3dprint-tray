@echo off
go build -ldflags "-s -w -H windowsgui" -o preheat.exe ./cmd/preheat
if errorlevel 1 exit /b 1
echo Bygget preheat.exe
