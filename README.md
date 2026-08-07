# AVmerger

哔哩哔哩(Bilibili)缓存视频合并工具

## 功能特性

- 🎬 **缓存视频处理**: 自动识别并处理 B 站客户端缓存的视频文件
- 🔗 **音视频合并**: 将分离的音频和视频流合并为完整的 MP4 文件
- 🎵 **音频转换**: 自动生成 OPUS 格式的音频文件
- 📁 **智能分类**: 根据关键词自动归档视频到 Audio/Video 目录
- 🖼️ **封面管理**: 批量提取和重命名封面图片
- 🔄 **安卓支持**: 支持从安卓设备导出并合并 B 站下载的视频
- 🛡️ **防重复处理**: 使用 BadgerDB 记录转换历史,避免重复处理同一视频
- 📊 **格式检测**: 自动识别 HEVC/AVC 编码并添加正确的标签
- 🌍 **跨平台**: 支持 macOS、Windows、Linux

## 系统要求

- **ffmpeg**: 用于音视频合并和转码
- **mediainfo**: 用于获取媒体文件信息

确保这两个工具已安装并在系统 PATH 中。

### 安装 ffmpeg

```bash
# macOS
brew install ffmpeg

# Windows
# 从 https://ffmpeg.org/download.html 下载并添加到 PATH

# Linux (Ubuntu/Debian)
sudo apt-get install ffmpeg
```

---

## 📥 快速下载

### 从 GitHub Releases 下载

预编译版本已为以下平台构建完成:

| 平台 | 架构 | 下载链接 |
| :---: | :---: | :---: |
| Linux | amd64 | [avmerger_linux_amd64](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_linux_amd64) |
| Linux | arm64 | [avmerger_linux_arm64](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_linux_arm64) |
| macOS | amd64 | [avmerger_darwin_amd64](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_darwin_amd64) |
| macOS | arm64 (Apple Silicon) | [avmerger_darwin_arm64](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_darwin_arm64) |
| Windows | amd64 | [avmerger_windows_amd64.exe](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_amd64.exe) |
| Windows | arm64 | [avmerger_windows_arm64.exe](https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_arm64.exe) |

### 一键安装命令

#### Linux/macOS

```bash
# 自动检测平台架构并下载
wget https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/') -O avmerger && chmod +x avmerger

# 移动到 PATH 路径(可选)
sudo mv avmerger /usr/local/bin/
```

#### Windows PowerShell

```powershell
# amd64 架构
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_amd64.exe" -OutFile "avmerger.exe"

# arm64 架构
Invoke-WebRequest -Uri "https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_arm64.exe" -OutFile "avmerger.exe"
```

#### Windows CMD

```cmd
REM amd64 架构
curl -L https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_amd64.exe -o avmerger.exe

REM arm64 架构
curl -L https://github.com/zhangyiming748/AVmerger/releases/latest/download/avmerger_windows_arm64.exe -o avmerger.exe
```

#### Homebrew (macOS/Linux)

```bash
# 如果使用 Homebrew，可以创建自定义 Formula
brew install --cask zhangyiming748/tap/avmerger
```

### 验证安装

```bash
# 检查版本
avmerger version

# 查看帮助
avmerger --help
```

---

## 快速开始

### 编译安装

```bash
git clone https://github.com/zhangyiming748/AVmerger.git
cd AVmerger
go build -o AVmerger
```

### 查看版本

```bash
./AVmerger version
./AVmerger --version
```

### 命令行用法

AVmerger 使用 Cobra 构建 CLI 界面,提供以下子命令:

```bash
Available Commands:
  client      处理 B 站客户端缓存视频
  a2p         转换安卓客户端下载目录
  cover       归档封面图片
  archive     归档合并后的视频文件
  rename      批量重命名文件
  version     显示版本号
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
```

---

## 命令详解

### 1. client - 处理 B 站 PC 端缓存视频

处理 B 站 PC/Mac 客户端下载的缓存视频,自动合并音视频流并生成可用文件。

**参数:**

- `-i, --src string`: B 站客户端缓存目录(可选,默认路径见下方)
- `-o, --dst string`: 输出目录(必填)
- `-a, --archive string`: 归档目录(可选,用于分类整理)
- `-k, --keyword string`: 分类关键词,多个用分号分隔(可选)

**使用示例:**

```bash
# 基本用法(自动检测默认缓存路径)
./AVmerger client -o ~/Videos/output

# 指定源目录和目标目录
./AVmerger client -i ~/Movies/bilibili -o ~/Videos/output

# 带自动分类(根据关键词创建歌手/UP主目录)
./AVmerger client -i ~/Movies/bilibili -o ~/Videos/output -a ~/Videos/archive -k "周杰伦;林俊杰"

# 多关键词分类
./AVmerger client -i ./cache -o ./output -a ./archive -k "Adele;Taylor Swift;周杰伦"
```

**默认缓存路径:**

- macOS: `~/Movies/bilibili`
- Windows/Linux: `~/Videos/bilibili`

**处理流程:**

1. 扫描 `videoInfo.json` 文件定位每个缓存视频
2. 识别并清理 `.m4s` 文件的加密头部
3. 使用 mediainfo 验证视频/音频流格式
4. 合并音视频流为 MP4 文件(保留原始编码 HEVC/AVC)
5. 生成 OPUS 格式的独立音频文件
6. 记录转换历史到数据库(避免重复处理)
7. 删除临时缓存文件

---

### 2. a2p - 转换安卓客户端下载目录

处理从安卓设备导出的 B 站客户端下载文件。

**参数:**

- `-i, --src string`: 安卓下载目录路径(必填,需包含 download 文件夹)
- `-o, --dst string`: 输出目录(必填)
- `-a, --archive string`: 归档目录(可选)
- `-k, --keyword string`: 分类关键词(可选)

**使用示例:**

```bash
# 基本用法
./AVmerger a2p -i /sdcard/Android/data/tv.danmaku.bili/download -o ~/Videos/output

# 带自动分类
./AVmerger a2p -i ./android_download -o ./output -a ./archive -k "古风;流行音乐"
```

**注意:**

- src 目录应该是包含音视频文件结构的 download 目录
- 程序会自动识别并合并分离的音视频流

---

### 3. cover - 归档封面图片

批量提取并整理视频封面图片。

**参数:**

- `-i, --src string`: 源目录(包含 cover.jpg 文件的父目录)(必填)
- `-o, --dst string`: 目标目录(存放整理后的封面)(必填)

**使用示例:**

```bash
# 提取所有封面图片
./AVmerger cover -i ~/Videos/bilibili -o ~/Pictures/covers

# 整理特定合集的封面
./AVmerger cover -i ./series -o ./cover_archive
```

**处理结果:**

```txt
covers/
├── {视频标题}_cover.jpg
├── {另一个视频}_cover.jpg
└── ...
```

### 4. archive - 分类归档视频文件

根据预设关键词或自定义关键词,将视频按类型(音频/视频)和创作者分类归档。

**参数:**

- `-i, --src string`: 源目录(包含合并后视频的目录)(必填)
- `-o, --dst string`: 目标目录(必填)
- `-k, --keyword string`: 分类关键词,多个用分号分隔(可选,不提供则使用内置关键词列表)

**使用示例:**

```bash
# 使用默认关键词列表分类
./AVmerger archive -i ~/Videos/output -o ~/Videos/archive

# 使用自定义关键词分类
./AVmerger archive -i ./videos -o ./categorized -k "周杰伦;林俊杰;Adele"

# 扩展默认关键词
./AVmerger archive -i ./videos -o ./archive -k "额外歌手名"

**分类逻辑:**
- `.mp4` → `{dst}/Video/{关键词}/`
- `.mp3`/.opus → `{dst}/Audio/{关键词}/`

**内置关键词示例:**
系统预置了 200+ 常用关键词,包括:
- 华语歌手: 周杰伦、林俊杰、张韶涵、王菲等
- 欧美歌手: Adele、Taylor Swift、Beyoncé、Ed Sheeran 等
- 日漫/J-POP: 坂井泉水、花澤香菜、Kiroro 等
- 器乐/轻音乐: 钢琴、古典、配乐等
- 也可通过 `-k` 参数添加自定义关键词

---

### 5. rename - 批量重命名文件

批量替换指定目录下所有文件名的特定字符串。

**参数:**
- `-d, --dir string`: 处理的根目录(必填)
- `-i, --src string`: 被替换的字符串(必填)
- `-o, --dst string`: 替换后的字符串(必填)

**使用示例:**

```bash
# 替换文件名中的特定文本
./AVmerger rename -d ~/Videos -i "旧名称" -o "新名称"

# 移除文件名中的标记
./AVmerger rename -d ~/Videos -i "[广告]" -o ""

# 修正拼写错误
./AVmerger rename -d ~/Videos -i "recieve" -o "receive"

# 统一格式化文件名
./AVmerger rename -d ./files -i "__" -o "_"
```

## 高级功能

### 智能分类归档

结合 `client`/`a2p` 命令的 `-a` 参数和 `-k` 关键词,可以实现自动化分类:

```bash
# 处理缓存并同时分类到歌手目录
./AVmerger client -i ./cache -o ./output -a ./library -k "周杰伦;林俊杰;Adele"
```

最终目录结构:

```shell
library/
├── Video/
│   ├── 周杰伦/
│   │   ├── 晴天.mp4
│   │   └── 七里香.mp4
│   └── Adele/
│       └── Rolling in the Deep.mp4
└── Audio/
    ├── 周杰伦/
    │   └── 晴天.opus
    └── Adele/
        └── Rolling in the Deep.opus
```

### 数据库去重

AVmerger 使用 BadgerDB 本地数据库记录已处理的视频(BVID),自动跳过重复转换:

```shell
⚠️ 数据库中已存在该 bid [bid=BV1xx4y12345, 上次转换时间=2026-08-07 13:30:00]，跳过转换
```

如需重新处理所有视频,可删除数据库文件:

```bash
# macOS 默认数据库位置
rm ~/Library/Application Support/AVmerger/db
```

### 元数据注入

合并后的视频会自动注入元数据:

- `title`: 视频标题
- `artist`: UP主/歌手名称
- `comment`: 下载完成时间

音频文件同样会注入相应的元信息。

---

## 技术细节

### 支持的格式

**输入格式:**

- B 站客户端缓存的 `.m4s` 文件(HEVC/AVC 编码)
- 安卓端下载的分离音视频流

**输出格式:**

- MP4 视频文件(保留原始编码器:hvc1/hevc 或 avc1/avc)
- OPUS 音频文件(160kbps, 音频优化配置)

### 视频处理流程

1. **扫描**: 查找所有 `videoInfo.json` 文件
2. **识别**: 定位对应的 `.m4s` 音视频文件
3. **验证**: 使用 FastMediaInfo 检查编码格式
4. **解密**: 移除 B 站缓存的加密头部(0x30 标记)
5. **合并**: ffmpeg 封装音视频流(`-c:v copy -c:a copy`)
6. **音频转换**: 提取音轨并编码为 OPUS
7. **元数据**: 注入视频信息和时间戳
8. **记录**: 保存到数据库避免重复
9. **清理**: 删除临时缓存文件

---

## 注意事项

⚠️ **重要提示:**

1. **源目录和目标目录不能相同** - 防止数据丢失
2. **磁盘空间** - 处理前确保有足够的存储空间(至少是源文件的 2 倍)
3. **不要中断处理** - 正在进行合并时不要停止程序
4. **ffmpeg 版本** - 建议使用 ffmpeg 4.0+ 版本以获得最佳兼容性
5. **编码支持** - 自动检测并正确处理 HEVC(H.265) 和 AVC(H.264) 编码
6. **日志记录** - 所有操作都会记录到 `avmerge.log` 文件,出现问题请查看日志

💡 **最佳实践:**

- 先小批量测试再处理大量视频
- 定期备份重要视频文件
- 使用 `-k` 参数预先规划分类策略
- 检查日志文件排查问题

---

## 项目结构

```shell
AVmerger/
├── main.go                 # 入口文件和 CLI 命令定义
├── core/                   # 核心业务逻辑
│   ├── merge.go           # 合并流程控制
│   └── ...
├── convert/               # 视频转换和合并
│   ├── convert.go        # B站缓存转换逻辑
│   └── ...
├── classify/             # 智能分类归档
│   └── classify.go       # 关键词匹配和文件移动
├── cover/                # 封面图片管理
│   └── cover.go
├── rename/               # 批量重命名
│   └── batchRename.go
├── replace/              # 文件名处理
│   └── filename.go
├── badgerDB/             # 数据库层
│   └── db.go            # BadgerDB 封装
├── util/                 # 工具函数
│   ├── cmd.go           # 命令执行
│   ├── file.go          # 文件操作
│   ├── io.go            # IO 工具
│   └── log.go           # 日志系统
└── merge/                # 底层合并逻辑
    ├── merge.go
    └── blv.go
```

---

## 开发与支持

### 构建

```bash
# 标准构建
go build -o AVmerger

# 带版本信息构建
go build -ldflags="-X main.version=1.0.0" -o AVmerger

# Windows 交叉编译
go build -o AVmerger.exe

# macOS ARM 交叉编译
go build -o AVmerger-darwin-arm64
```

### 运行测试

```bash
go test ./...
```

### 使用 Go Module

如果你想在其他 Go 项目中引入 AVmerger 的核心功能:

```bash
go get github.com/zhangyiming748/AVmerger
```

---

## License

MIT License

---

## 贡献

欢迎提交 Issue 和 Pull Request!

---

**感谢使用 AVmerger,享受你的离线视频收藏!** 🎬
