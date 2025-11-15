@echo off
chcp 65001 >nul
echo ========================================
echo 打包当前系统可执行文件
echo Packaging Current Platform Executable
echo ========================================
echo.

REM 检查可执行文件是否存在
if not exist "fontops-windows-amd64.exe" (
    echo 错误: 找不到 fontops-windows-amd64.exe
    echo ERROR: fontops-windows-amd64.exe not found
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
set PACKAGE_NAME=fontops-windows-amd64-%VERSION%
set PACKAGE_PATH=%PACKAGE_DIR%\%PACKAGE_NAME%

REM 创建临时目录
if exist "%PACKAGE_PATH%" rmdir /s /q "%PACKAGE_PATH%"
mkdir "%PACKAGE_PATH%"
if errorlevel 1 (
    echo 错误: 无法创建目录 %PACKAGE_PATH%
    echo ERROR: Failed to create directory %PACKAGE_PATH%
    pause
    exit /b 1
)

echo 正在打包...
echo Packaging...

REM 复制可执行文件
copy "fontops-windows-amd64.exe" "%PACKAGE_PATH%\" >nul
if errorlevel 1 (
    echo 错误: 复制文件失败
    echo ERROR: Failed to copy file
    echo 源文件: fontops-windows-amd64.exe
    echo 目标目录: %PACKAGE_PATH%
    pause
    exit /b 1
)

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
    echo 使用方法 / Usage
    echo ========================================
    echo.
    echo 1. 列出字体中的字符 / List characters in font:
    echo    fontops-windows-amd64.exe list ^<font-file^>
    echo.
    echo 2. 创建字体子集 / Create subset font:
    echo    fontops-windows-amd64.exe subset ^<input^> ^<output^> [options]
    echo.
    echo 选项 / Options:
    echo    --chars ^<string^>              保留指定字符 / Keep specified characters
    echo    --codepoints ^<list^>           保留指定Unicode码点 / Keep specified Unicode codepoints
    echo    --remove-chars ^<string^>       移除指定字符 / Remove specified characters
    echo    --remove-codepoints ^<list^>    移除指定Unicode码点 / Remove specified Unicode codepoints
    echo    --no-notdef                     不保留.notdef字形 / Don't keep .notdef glyph
    echo.
    echo 示例 / Examples:
    echo    fontops-windows-amd64.exe list font.ttf
    echo    fontops-windows-amd64.exe subset input.ttf output.ttf --chars "ABCDEFG"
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
pause

