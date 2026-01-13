@echo off
echo Building auth service for Linux container...
set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64

go build -o build\auth .

cd build && ls -la
if %errorlevel% neq 0 exit /b %errorlevel%
echo Build complete: build\auth
