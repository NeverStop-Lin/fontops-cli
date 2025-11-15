# fontops - 字体文件操作命令行工具

跨平台字体文件操作工具，设计用于从 Unity 插件调用。提供列出字体文件中的字符和创建字体子集（移除不必要的字符）的功能。

## 功能特性

- **列出字符**：查看字体文件支持的所有字符
- **字体子集**：通过保留或移除特定字符来创建字体子集
- **JSON 输出**：所有输出均为 JSON 格式，便于程序解析
- **跨平台**：支持 Windows、Linux 和 macOS 的独立可执行文件（无需运行时环境）

## 安装

### 从源码构建

1. 安装 Go 1.21 或更高版本
2. 克隆此仓库
3. 运行构建脚本

**Windows:**
```cmd
build-all.bat       # 构建所有平台
```

**手动构建:**
```bash
# 构建当前平台
go build -o fontops.exe ./cmd/fontops

# 构建所有平台
set GOOS=windows && set GOARCH=amd64 && go build -o fontops-windows-amd64.exe ./cmd/fontops
set GOOS=windows && set GOARCH=arm64 && go build -o fontops-windows-arm64.exe ./cmd/fontops
set GOOS=linux && set GOARCH=amd64 && go build -o fontops-linux-amd64 ./cmd/fontops
set GOOS=darwin && set GOARCH=amd64 && go build -o fontops-macos-amd64 ./cmd/fontops
set GOOS=darwin && set GOARCH=arm64 && go build -o fontops-macos-arm64 ./cmd/fontops
```

可执行文件将在项目根目录创建。

## 使用方法

### 列出字体中的字符

```bash
fontops list <font-file>
```

**示例：**
```bash
fontops list font.ttf
```

**输出 (JSON)：**
```json
{
  "font_path": "font.ttf",
  "font_name": "Example Font",
  "total_glyphs": 1234,
  "characters": [
    {"code": 65, "char": "A", "glyph_id": 1},
    {"code": 66, "char": "B", "glyph_id": 2}
  ]
}
```

### 创建字体子集

```bash
fontops subset <input> <output> [options]
```

**选项：**
- `--chars <string>`: 要保留的字符（例如："ABCDEFG"）
- `--codepoints <list>`: 要保留的 Unicode 码点（例如："65,66,67,68"）
- `--remove-chars <string>`: 要移除的字符
- `--remove-codepoints <list>`: 要移除的 Unicode 码点
- `--no-notdef`: 不保留 .notdef 字形

**示例：**

保留特定字符：
```bash
fontops subset input.ttf output.ttf --chars "ABCDEFG"
```

保留特定 Unicode 码点：
```bash
fontops subset input.ttf output.ttf --codepoints "65,66,67,68"
```

移除特定字符：
```bash
fontops subset input.ttf output.ttf --remove-chars "xyz"
```

**输出 (JSON)：**
```json
{
  "status": "success",
  "input_file": "input.ttf",
  "output_file": "output.ttf",
  "original_size": 1024000,
  "subset_size": 256000,
  "original_glyphs": 1234,
  "subset_glyphs": 128,
  "removed_glyphs": 1106
}
```

## 支持的字体格式

- TTF (TrueType Font)
- OTF (OpenType Font)

## 错误处理

所有错误都以 JSON 格式返回：
```json
{
  "error": "font file not found: example.ttf"
}
```

## 技术说明

- 字体子集功能使用简化实现。完整子集需要复杂的表操作（cmap、glyf、loca、maxp、hmtx/vmtx 等）
- 创建子集时工具保留原始字体结构
- 对于复杂的子集需求，请考虑使用专门的字体操作库

## 打包

使用打包脚本创建分发包：

```cmd
package-current.bat    # 打包当前系统（Windows）
package-all.bat       # 打包所有平台
```

打包文件将创建在 `packages` 目录中。

## 许可证

本项目按原样提供，用于 Unity 插件。

## 贡献

欢迎贡献。请确保代码遵循项目的编码标准并包含适当的错误处理。
