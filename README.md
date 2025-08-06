# img2cton - AI图像处理工具

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.23+-green.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

## 📖 简介

`img2cton` 是一个强大的AI图像处理命令行工具，基于阿里云DashScope万相大模型，提供多种图像AI处理功能。支持人像风格重绘、图像风格编辑、文本转图片生成、图片转视频等功能，同时集成腾讯云COS存储服务。

## ✨ 功能特性

- 🎨 **人像风格重绘** - 11种预设风格，包括二次元、小清新、复古漫画等
- ✏️ **图像风格编辑** - 基于文本提示词的智能图像编辑
- 🖼️ **文本转图片** - 将文本描述转换为高质量图片
- 🎬 **图片转视频** - 将静态图片转换为动态视频
- 🎞️ **视频帧提取** - 从视频中提取指定时间点或首/尾帧图片
- 🔗 **视频链生成** - 基于起始图片和多个提示词生成连续视频故事
- 📐 **多角度图片生成** - 基于单张图片生成正面、侧面、背面等不同角度视图
- ☁️ **云存储集成** - 自动上传图片到腾讯云COS
- 📊 **异步任务处理** - 自动轮询任务状态，实时显示进度
- 🔧 **模块化设计** - 清晰的命令结构，易于使用和扩展

## 🚀 快速开始

### 环境要求

- Go 1.23+
- 阿里云DashScope API密钥
- 腾讯云COS配置（可选）
- FFmpeg（视频处理功能需要）

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd caton2video

# 安装依赖
go mod tidy

# 编译
go build -o img2cton

# 或者直接运行
go run main.go --help
```

### 安装FFmpeg（视频功能需要）

```bash
# macOS
brew install ffmpeg

# Ubuntu/Debian
sudo apt update
sudo apt install ffmpeg

# CentOS/RHEL
sudo yum install ffmpeg
# 或者
sudo dnf install ffmpeg

# Windows
# 从 https://ffmpeg.org/download.html 下载并添加到PATH
```

### 配置环境变量

创建 `.env` 文件或设置环境变量：

```bash
# 必需配置
DASHSCOPE_API_KEY=your_dashscope_api_key

# COS配置（如果需要上传功能）
COS_SECRET_ID=your_cos_secret_id
COS_SECRET_KEY=your_cos_secret_key
COS_REGION=your_cos_region
COS_BUCKET=your_cos_bucket
```

## 📋 命令概览

```bash
# 查看帮助
./img2cton --help

# 查看可用风格
./img2cton style-repaint --list-styles

# 人像风格重绘
./img2cton style-repaint -i photo.jpg -s 3

# 图像编辑
./img2cton image-edit -i house.jpg -p "把房子变成木板风格" -n 2

# 文本转图片
./img2cton text2image -p "一只可爱的小猫" -s "1024*1024" -n 2

# 图片转视频
./img2cton img2video -i photo.jpg -p "让图片中的人物动起来" -r "1080P"

# 视频帧提取
./img2cton extract-frame -i video.mp4 -t "5s" -o output/

# 视频链生成
./img2cton video-chain -i start.jpg -p "人物走路,人物奔跑,人物停下" -r "480P"

# 多角度图片生成 (其实是mp4,自行改生成后的扩展名预览)
./img2cton generate-angles -i photo.jpg -p "正面,侧面,背面" -o output/angles/
```

## 🎨 人像风格重绘

支持11种预设风格，轻松转换人像照片风格。

### 可用风格列表

| 索引 | 风格名称 | 描述 |
|------|----------|------|
| -1   | 参考上传图像风格 | 根据上传的参考图像进行风格转换 |
| 0    | 复古漫画 | 复古漫画风格，怀旧色调 |
| 1    | 3D童话 | 3D童话风格，梦幻立体效果 |
| 2    | 二次元 | 二次元动漫风格，日系画风 |
| 3    | 小清新 | 小清新风格，清淡自然色调 |
| 4    | 未来科技 | 未来科技风格，赛博朋克感 |
| 5    | 国画古风 | 国画古风，水墨画效果 |
| 6    | 将军百战 | 将军百战风格，英雄气概 |
| 7    | 炫彩卡通 | 炫彩卡通风格，色彩鲜艳 |
| 8    | 清雅国风 | 清雅国风，古典优雅 |
| 9    | 喜迎新年 | 喜迎新年风格，节日氛围 |

### 使用示例

```bash
# 查看所有可用风格
./img2cton style-repaint --list-styles

# 查看特定风格详情
./img2cton style-repaint --style-info 3

# 使用小清新风格重绘人像
./img2cton style-repaint -i portrait.jpg -s 3

# 使用二次元风格
./img2cton style-repaint -i photo.png --style 2
```

## ✏️ 图像风格编辑

基于文本提示词进行智能图像编辑，支持风格转换、场景变换等。

```bash
# 基础编辑
./img2cton image-edit -i house.jpg -p "把房子变成木板风格"

# 生成多张变体
./img2cton image-edit -i building.png -p "转换为卡通风格" -n 3

# 详细提示词
./img2cton image-edit -i landscape.jpg -p "将白天场景转换为夜晚，添加星空和月亮"
```

## 🖼️ 文本转图片

将文本描述转换为高质量图片，支持多种尺寸和数量。

```bash
# 基础生成
./img2cton text2image -p "一只可爱的小猫"

# 指定尺寸和数量
./img2cton text2image -p "未来城市风景" -s "1024*1024" -n 2

# 复杂描述
./img2cton text2image -p "夕阳下的樱花树，动漫风格，高质量" -s "512*768"
```

### 支持的图片尺寸

- `1024*1024` (默认)
- `720*1280`
- `1280*720`
- `512*512`
- `512*768`
- `768*512`

## 🎬 图片转视频

将静态图片转换为动态视频，添加动态效果。

```bash
# 基础转换
./img2cton img2video -i photo.jpg -p "让图片中的人物动起来"

# 指定分辨率
./img2cton img2video -i landscape.png -p "添加流动的水和飘动的云" -r "1024*576"

# 启用提示词扩展
./img2cton img2video -i portrait.jpg -p "眨眼和微笑" --extend
```

### 支持的视频分辨率

- `1080P` (默认，1920x1080)
- `480P` (640x480)

## 🎞️ 视频帧提取

从视频文件中提取指定时间点的帧图片，支持多种时间格式。

```bash
# 提取5秒处的帧
./img2cton extract-frame -i video.mp4 -t "5s"

# 提取首帧
./img2cton extract-frame -i video.mp4 -t "first"

# 提取尾帧
./img2cton extract-frame -i video.mp4 -t "last"

# 提取1分30秒处的帧
./img2cton extract-frame -i video.mp4 -t "1m30s"

# 指定输出目录
./img2cton extract-frame -i video.mp4 -t "10s" -o "frames/"
```

### 支持的时间格式

- `5s` - 5秒
- `1m30s` - 1分30秒
- `2h15m30s` - 2小时15分30秒
- `first` - 视频首帧
- `last` - 视频尾帧

## 🔗 视频链生成

基于起始图片和一系列提示词，生成连续的视频片段并合并成完整视频。每个视频片段的最后一帧会作为下一个视频片段的起始图片。

```bash
# 使用逗号分隔的提示词
./img2cton video-chain -i start.jpg -p "人物开始走路,人物加速奔跑,人物跳跃过障碍"

# 从文件读取提示词列表
./img2cton video-chain -i start.jpg --prompts-file prompts.txt

# 指定输出文件名和分辨率
./img2cton video-chain -i start.jpg -p "场景1,场景2,场景3" --output final_video.mp4 -r 480P

# 保留中间生成的帧图片和视频片段
./img2cton video-chain -i start.jpg -p "动作1,动作2" --keep-frames --keep-videos
```

### 提示词文件格式

创建 `prompts.txt` 文件，每行一个提示词：

```text
一个人慢慢站起来
人物开始缓慢向前走
人物加速奔跑起来
人物突然停下来回头看
```

## 📐 多角度图片生成

基于单张图片生成不同角度的视图，适用于人物肖像、产品展示等场景。

这里生成的是视频，保存的是图片的后缀，需要改为mp4格式的扩展名，即可查看

```bash
# 生成正面、侧面、背面图片
./img2cton generate-angles -i photo.jpg -p "正面视角的人物肖像,侧面轮廓的人物肖像,背面轮廓的人物肖像"

# 自定义角度描述
./img2cton generate-angles -i product.jpg -p "产品正面图,产品左侧图,产品右侧图,产品背面图"

# 指定输出目录
./img2cton generate-angles -i portrait.jpg -p "正面,侧面,背面" -o "output/angles/"
```

### 常用角度提示词

- **人物肖像**: `正面视角的人物肖像`, `侧面轮廓的人物肖像`, `背面轮廓的人物肖像`
- **产品展示**: `产品正面图`, `产品侧面图`, `产品背面图`
- **建筑物**: `建筑正面视图`, `建筑侧面视图`, `建筑背面视图`

## 🔧 高级配置

### 全局参数

```bash
# 指定配置文件
./img2cton --config /path/to/config.env

# 启用详细输出
./img2cton --verbose

# 查看版本信息
./img2cton --version
```

### 配置文件示例

创建 `.env` 配置文件：

```env
# DashScope API配置
DASHSCOPE_API_KEY=your_api_key_here

# 腾讯云COS配置
COS_SECRET_ID=your_secret_id
COS_SECRET_KEY=your_secret_key
COS_REGION=ap-beijing
COS_BUCKET=your-bucket-name

# 可选配置
MAX_WAIT_TIME=300
RETRY_ATTEMPTS=3
```

## 📁 项目结构

```
caton2video/
├── cmd/                    # 命令行接口
│   ├── root.go            # 根命令和全局配置
│   ├── common.go          # 共享工具函数
│   ├── repaint.go         # 人像风格重绘命令
│   ├── edit.go            # 图像编辑命令
│   ├── text2image.go      # 文本转图片命令
│   ├── img2video.go       # 图片转视频命令
│   ├── extract_frame.go   # 视频帧提取命令
│   ├── video_chain.go     # 视频链生成命令
│   ├── generate_angles.go # 多角度图片生成命令
│   └── server.go          # HTTP服务器命令
├── service/               # 业务逻辑服务
│   ├── style_repaint.go   # 人像风格重绘服务
│   ├── image_edit.go      # 图像编辑服务
│   ├── text2image.go      # 文本转图片服务
│   ├── image2video.go     # 图片转视频服务
│   └── cos_service.go     # COS存储服务
├── main.go                # 主入口文件
├── go.mod                 # Go模块配置
└── README.md              # 项目说明文档
```

## 🔗 API支持

除了命令行工具外，还可以启动HTTP服务器提供API接口：

```bash
# 启动HTTP服务器
./img2cton server

# 默认端口：8080
# 访问 http://localhost:8080 查看API文档
```

## 🐛 常见问题

### Q: 提示"DASHSCOPE_API_KEY未设置"

A: 请确保设置了环境变量或在.env文件中配置了API密钥。

### Q: 图片上传失败

A: 请检查腾讯云COS配置是否正确，确保有相应的权限。

### Q: 任务一直处于等待状态

A: 可能是API配额不足或网络问题，可以使用`--verbose`参数查看详细日志。

### Q: 生成的图片质量不满意

A: 尝试调整提示词描述，使其更加具体和详细。

### Q: 视频处理功能提示FFmpeg未安装

A: 请先安装FFmpeg：
- macOS: `brew install ffmpeg`
- Ubuntu: `sudo apt install ffmpeg`  
- Windows: 从 https://ffmpeg.org/download.html 下载

### Q: 视频链生成失败

A: 确保：
1. 起始图片文件存在且格式正确
2. 提示词列表不为空
3. 有足够的磁盘空间存储中间文件
4. FFmpeg已正确安装

### Q: 多角度图片生成效果不理想

A: 尝试：
1. 使用更具体的角度描述提示词
2. 确保原图片清晰度较高
3. 调整提示词中的风格描述

## 🤝 贡献指南

欢迎提交Issue和Pull Request来改进项目！

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证。详情请参阅 [LICENSE](LICENSE) 文件。

## 🙏 致谢

- [阿里云DashScope](https://dashscope.aliyun.com/) - 提供AI图像处理能力
- [腾讯云COS](https://cloud.tencent.com/product/cos) - 提供对象存储服务
- [Cobra](https://github.com/spf13/cobra) - 命令行框架



⭐ 如果这个项目对你有帮助，请给个Star支持一下！
