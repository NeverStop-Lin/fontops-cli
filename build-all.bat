@echo off
chcp 65001 >nul
echo ========================================
echo Building fontops for all platforms...
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>&1
if errorlevel 1 (
    echo ERROR: Go is not installed or not in PATH!
    echo Please install Go from https://golang.org/dl/
    echo.
    pause
    exit /b 1
)

echo Checking Go version...
go version
echo.

REM Download dependencies first
echo Downloading dependencies...
go mod download
if errorlevel 1 (
    echo ERROR: Failed to download dependencies!
    echo.
    pause
    exit /b 1
)
echo.

REM Test build first
echo Testing build...
go build ./cmd/fontops
if errorlevel 1 (
    echo ERROR: Build test failed! Please check the errors above.
    echo.
    pause
    exit /b 1
)
echo Build test passed!
echo.

REM Clean old files
echo Cleaning old build files...
del /q fontops-* 2>nul
del /q fontops.exe 2>nul
echo.

echo [1/5] Building Windows (amd64/x64)...
set GOOS=windows
set GOARCH=amd64
go build -o fontops-windows-amd64.exe ./cmd/fontops
if errorlevel 1 (
    echo ERROR: Windows amd64 build failed!
    echo.
    pause
    exit /b 1
)
echo OK
echo.

echo [2/5] Building Windows (arm64)...
set GOOS=windows
set GOARCH=arm64
go build -o fontops-windows-arm64.exe ./cmd/fontops
if errorlevel 1 (
    echo ERROR: Windows arm64 build failed!
    echo.
    pause
    exit /b 1
)
echo OK
echo.

echo [3/5] Building Linux (amd64)...
set GOOS=linux
set GOARCH=amd64
go build -o fontops-linux-amd64 ./cmd/fontops
if errorlevel 1 (
    echo ERROR: Linux build failed!
    echo.
    pause
    exit /b 1
)
echo OK
echo.

echo [4/5] Building macOS Intel (amd64)...
set GOOS=darwin
set GOARCH=amd64
go build -o fontops-macos-amd64 ./cmd/fontops
if errorlevel 1 (
    echo ERROR: macOS Intel build failed!
    echo.
    pause
    exit /b 1
)
echo OK
echo.

echo [5/5] Building macOS Apple Silicon (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -o fontops-macos-arm64 ./cmd/fontops
if errorlevel 1 (
    echo ERROR: macOS ARM64 build failed!
    echo.
    pause
    exit /b 1
)
echo OK
echo.

echo ========================================
echo Build complete! Generated files:
echo ========================================
dir /b fontops-* 2>nul
if errorlevel 1 (
    echo No files found! Build may have failed.
) else (
    echo.
    echo All platforms built successfully!
)
echo.
pause

