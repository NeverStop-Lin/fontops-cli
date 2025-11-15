@echo off
chcp 65001 >nul
echo ========================================
echo 打包所有平台可执行文件
echo Packaging All Platform Executables
echo ========================================
echo.

REM 检查可执行文件是否存在
set MISSING_FILES=0
if not exist "fontops-windows-amd64.exe" (
    echo 警告: 找不到 fontops-windows-amd64.exe
    echo WARNING: fontops-windows-amd64.exe not found
    set /a MISSING_FILES+=1
)
if not exist "fontops-windows-arm64.exe" (
    echo 警告: 找不到 fontops-windows-arm64.exe
    echo WARNING: fontops-windows-arm64.exe not found
    set /a MISSING_FILES+=1
)
if not exist "fontops-linux-amd64" (
    echo 警告: 找不到 fontops-linux-amd64
    echo WARNING: fontops-linux-amd64 not found
    set /a MISSING_FILES+=1
)
if not exist "fontops-macos-amd64" (
    echo 警告: 找不到 fontops-macos-amd64
    echo WARNING: fontops-macos-amd64 not found
    set /a MISSING_FILES+=1
)
if not exist "fontops-macos-arm64" (
    echo 警告: 找不到 fontops-macos-arm64
    echo WARNING: fontops-macos-arm64 not found
    set /a MISSING_FILES+=1
)

if %MISSING_FILES% GTR 0 (
    echo.
    echo 错误: 缺少 %MISSING_FILES% 个可执行文件
    echo ERROR: Missing %MISSING_FILES% executable files
    echo.
    echo 请先运行 build-all.bat 进行编译
    echo Please run build-all.bat to build first
    echo.
    pause
    exit /b 1
)

REM 创建打包目录
set PACKAGE_DIR=packages
if not exist "%PACKAGE_DIR%" mkdir "%PACKAGE_DIR%"

REM 创建版本号（使用日期时间）
for /f "tokens=*" %%I in ('powershell -Command "Get-Date -Format \"yyyyMMdd-HHmmss\""') do set VERSION=%%I
set PACKAGE_NAME=fontops-all-platforms-%VERSION%
set PACKAGE_PATH=%PACKAGE_DIR%\%PACKAGE_NAME%

REM 创建临时目录
if exist "%PACKAGE_PATH%" rmdir /s /q "%PACKAGE_PATH%"
mkdir "%PACKAGE_PATH%"

echo 正在打包...
echo Packaging...

REM 创建平台子目录并复制文件
echo 复制 Windows x64 版本...
mkdir "%PACKAGE_PATH%\windows-amd64"
copy "fontops-windows-amd64.exe" "%PACKAGE_PATH%\windows-amd64\" >nul

echo 复制 Windows ARM64 版本...
mkdir "%PACKAGE_PATH%\windows-arm64"
copy "fontops-windows-arm64.exe" "%PACKAGE_PATH%\windows-arm64\" >nul

echo 复制 Linux 版本...
mkdir "%PACKAGE_PATH%\linux-amd64"
copy "fontops-linux-amd64" "%PACKAGE_PATH%\linux-amd64\" >nul

echo 复制 macOS Intel 版本...
mkdir "%PACKAGE_PATH%\macos-amd64"
copy "fontops-macos-amd64" "%PACKAGE_PATH%\macos-amd64\" >nul

echo 复制 macOS ARM 版本...
mkdir "%PACKAGE_PATH%\macos-arm64"
copy "fontops-macos-arm64" "%PACKAGE_PATH%\macos-arm64\" >nul

REM 复制README
if exist "README.md" copy "README.md" "%PACKAGE_PATH%\" >nul

REM 创建使用说明文件
echo 创建使用说明...
echo Creating usage instructions...
(
    echo fontops - 字体文件操作工具
    echo Font File Operations CLI Tool
    echo.
    echo ========================================
    echo 平台说明 / Platform Information
    echo ========================================
    echo.
    echo Windows x64 ^(Intel/AMD 64-bit^):
    echo    windows-amd64\fontops-windows-amd64.exe
    echo.
    echo Windows ARM64 ^(Surface Pro X, Windows 11 ARM^):
    echo    windows-arm64\fontops-windows-arm64.exe
    echo.
    echo Linux:
    echo    linux-amd64\fontops-linux-amd64
    echo    使用前请添加执行权限: chmod +x fontops-linux-amd64
    echo    Add execute permission: chmod +x fontops-linux-amd64
    echo.
    echo macOS Intel:
    echo    macos-amd64\fontops-macos-amd64
    echo    使用前请添加执行权限: chmod +x fontops-macos-amd64
    echo    Add execute permission: chmod +x fontops-macos-amd64
    echo.
    echo macOS Apple Silicon:
    echo    macos-arm64\fontops-macos-arm64
    echo    使用前请添加执行权限: chmod +x fontops-macos-arm64
    echo    Add execute permission: chmod +x fontops-macos-arm64
    echo.
    echo ========================================
    echo 使用方法 / Usage
    echo ========================================
    echo.
    echo 1. 列出字体中的字符 / List characters in font:
    echo    [可执行文件] list ^<font-file^>
    echo    [executable] list ^<font-file^>
    echo.
    echo 2. 创建字体子集 / Create subset font:
    echo    [可执行文件] subset ^<input^> ^<output^> [options]
    echo    [executable] subset ^<input^> ^<output^> [options]
    echo.
    echo 选项 / Options:
    echo    --chars ^<string^>              保留指定字符 / Keep specified characters
    echo    --codepoints ^<list^>           保留指定Unicode码点 / Keep specified Unicode codepoints
    echo    --remove-chars ^<string^>       移除指定字符 / Remove specified characters
    echo    --remove-codepoints ^<list^>    移除指定Unicode码点 / Remove specified Unicode codepoints
    echo    --no-notdef                     不保留.notdef字形 / Don't keep .notdef glyph
    echo.
    echo 示例 / Examples:
    echo    Windows x64:  fontops-windows-amd64.exe list font.ttf
    echo    Windows ARM:  fontops-windows-arm64.exe list font.ttf
    echo    Linux:        ./fontops-linux-amd64 list font.ttf
    echo    macOS:        ./fontops-macos-amd64 list font.ttf
    echo.
    echo    Windows x64:  fontops-windows-amd64.exe subset input.ttf output.ttf --chars "ABCDEFG"
    echo    Windows ARM:  fontops-windows-arm64.exe subset input.ttf output.ttf --chars "ABCDEFG"
    echo    Linux:        ./fontops-linux-amd64 subset input.ttf output.ttf --chars "ABCDEFG"
    echo    macOS:        ./fontops-macos-amd64 subset input.ttf output.ttf --chars "ABCDEFG"
    echo.
    echo 详细文档请查看 README.md
    echo For detailed documentation, see README.md
) > "%PACKAGE_PATH%\使用说明.txt"

REM 创建ZIP压缩包
echo 正在创建压缩包...
echo Creating ZIP archive...
cd "%PACKAGE_DIR%"
if exist "%PACKAGE_NAME%.zip" del "%PACKAGE_NAME%.zip"

REM 使用PowerShell创建ZIP
powershell -Command "Compress-Archive -Path '%PACKAGE_NAME%' -DestinationPath '%PACKAGE_NAME%.zip' -Force"
if errorlevel 1 (
    echo 警告: 无法创建ZIP文件，请手动压缩 %PACKAGE_NAME% 目录
    echo WARNING: Failed to create ZIP, please manually compress %PACKAGE_NAME% directory
) else (
    echo ZIP文件创建成功: %PACKAGE_NAME%.zip
    echo ZIP file created: %PACKAGE_NAME%.zip
)

cd ..

REM 显示结果
echo.
echo ========================================
echo 打包完成！/ Packaging Complete!
echo ========================================
echo.
echo 打包目录: %PACKAGE_PATH%
echo Package directory: %PACKAGE_PATH%
echo.
if exist "%PACKAGE_DIR%\%PACKAGE_NAME%.zip" (
    echo ZIP文件: %PACKAGE_DIR%\%PACKAGE_NAME%.zip
    echo ZIP file: %PACKAGE_DIR%\%PACKAGE_NAME%.zip
    for %%A in ("%PACKAGE_DIR%\%PACKAGE_NAME%.zip") do echo 文件大小: %%~zA bytes
    for %%A in ("%PACKAGE_DIR%\%PACKAGE_NAME%.zip") do echo File size: %%~zA bytes
)
echo.
echo 包含的平台 / Included platforms:
dir /b "%PACKAGE_PATH%"
echo.
pause

