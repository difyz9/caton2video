/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	extractVideoPath string
	outputDirExtract string
	framePosition    string
)

// extractFrameCmd represents the extract-frame command
var extractFrameCmd = &cobra.Command{
	Use:   "extract-frame",
	Short: "从视频中提取帧图片",
	Long:  "从本地视频文件或URL中提取指定位置的帧图片，支持提取最后一帧、第一帧或指定时间点的帧",
	Example: `  # 提取视频最后一帧
  img2cton extract-frame -i video.mp4

  # 提取视频第一帧
  img2cton extract-frame -i video.mp4 --position first

  # 提取指定时间点的帧（如10秒处）
  img2cton extract-frame -i video.mp4 --position 10s

  # 提取指定帧位置的图片并保存到指定目录
  img2cton extract-frame -i video.mp4 --position last --output ./frames`,
	RunE: runExtractFrame,
}

func init() {
	rootCmd.AddCommand(extractFrameCmd)

	// 视频帧提取命令标志
	extractFrameCmd.Flags().StringVarP(&extractVideoPath, "input", "i", "", "视频文件路径或URL (必需)")
	extractFrameCmd.Flags().StringVar(&framePosition, "position", "last", "提取位置: last(最后一帧), first(第一帧), 或时间如'10s'(10秒处) (默认: last)")
	extractFrameCmd.Flags().StringVar(&outputDirExtract, "output", "./output", "图片保存目录 (默认: ./output)")
	extractFrameCmd.MarkFlagRequired("input")
}

// 执行视频帧提取
func runExtractFrame(cmd *cobra.Command, args []string) error {
	// 加载配置
	if err := loadConfig(); err != nil {
		return err
	}
	
	// 验证输入文件
	if extractVideoPath == "" {
		return fmt.Errorf("请指定视频文件路径")
	}
	
	// 验证位置参数
	if !isValidPosition(framePosition) {
		return fmt.Errorf("无效的位置参数: %s，支持的格式: last, first, 或时间如'10s'", framePosition)
	}
	
	var videoPath string
	
	// 检查是否为本地文件
	if isLocalVideoFile(extractVideoPath) {
		// 验证本地文件是否存在
		if _, err := os.Stat(extractVideoPath); os.IsNotExist(err) {
			return fmt.Errorf("视频文件不存在: %s", extractVideoPath)
		}
		videoPath = extractVideoPath
		fmt.Printf("📹 处理本地视频文件: %s\n", videoPath)
	} else if isURL(extractVideoPath) {
		// 如果是URL，需要先下载
		fmt.Printf("📥 正在下载视频文件...\n")
		downloadedPath, err := downloadVideoToTemp(extractVideoPath)
		if err != nil {
			return fmt.Errorf("下载视频失败: %v", err)
		}
		videoPath = downloadedPath
		defer os.Remove(downloadedPath) // 处理完成后删除临时文件
		fmt.Printf("✅ 视频下载完成: %s\n", videoPath)
	} else {
		return fmt.Errorf("无效的视频路径: %s", extractVideoPath)
	}
	
	// 提取帧
	fmt.Printf("\n开始提取视频帧...\n")
	fmt.Printf("视频路径: %s\n", videoPath)
	fmt.Printf("提取位置: %s\n", framePosition)
	fmt.Printf("输出目录: %s\n", outputDirExtract)
	
	outputPath, err := extractVideoFrame(videoPath, framePosition, outputDirExtract)
	if err != nil {
		return fmt.Errorf("提取帧失败: %v", err)
	}
	
	fmt.Printf("\n🎉 帧提取完成!\n")
	fmt.Printf("✅ 图片已保存: %s\n", outputPath)
	
	return nil
}

// isLocalVideoFile 检查是否为本地视频文件
func isLocalVideoFile(path string) bool {
	if isURL(path) {
		return false
	}
	
	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(path))
	videoExts := []string{".mp4", ".avi", ".mov", ".mkv", ".wmv", ".flv", ".webm", ".m4v"}
	
	for _, validExt := range videoExts {
		if ext == validExt {
			return true
		}
	}
	
	return false
}

// isValidPosition 验证位置参数
func isValidPosition(position string) bool {
	if position == "last" || position == "first" {
		return true
	}
	
	// 检查是否为时间格式，如 "10s", "1m30s", "01:30" 等
	if strings.HasSuffix(position, "s") || strings.HasSuffix(position, "m") || strings.Contains(position, ":") {
		return true
	}
	
	return false
}

// downloadVideoToTemp 下载视频到临时文件
func downloadVideoToTemp(videoURL string) (string, error) {
	// 创建临时目录
	tempDir := "./temp"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("创建临时目录失败: %v", err)
	}
	
	// 生成临时文件名
	timestamp := time.Now().Format("20060102_150405")
	
	// 使用通用下载函数下载视频
	downloadedPath, err := downloadFile(videoURL, tempDir, FileTypeVideo, fmt.Sprintf("temp_video_%s", timestamp))
	if err != nil {
		return "", err
	}
	
	return downloadedPath, nil
}

// extractVideoFrame 提取视频帧 (使用FFmpeg)
func extractVideoFrame(videoPath, position, outputDir string) (string, error) {
	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("创建输出目录失败: %v", err)
	}
	
	// 生成输出文件名
	timestamp := time.Now().Format("20060102_150405")
	outputFile := filepath.Join(outputDir, fmt.Sprintf("frame_%s_%s.jpg", position, timestamp))
	
	// 构建FFmpeg命令参数
	var timeArg string
	switch position {
	case "first":
		timeArg = "00:00:00.1" // 第一帧（0.1秒处）
	case "last":
		// 获取视频时长并计算最后一帧的时间
		duration, err := getVideoDuration(videoPath)
		if err != nil {
			return "", fmt.Errorf("获取视频时长失败: %v", err)
		}
		// 从结尾前0.1秒提取帧
		timeArg = fmt.Sprintf("%.1f", duration-0.1)
	default:
		// 用户指定的时间
		timeArg = position
	}
	
	// 使用FFmpeg提取帧
	err := runFFmpegExtractFrame(videoPath, timeArg, outputFile)
	if err != nil {
		return "", err
	}
	
	return outputFile, nil
}

// getVideoDuration 获取视频时长（使用FFprobe）
func getVideoDuration(videoPath string) (float64, error) {
	if !isFFmpegInstalled() {
		// 如果没有FFmpeg，返回默认值
		return 10.0, nil
	}
	
	// 使用ffprobe获取视频时长
	cmd := exec.Command("ffprobe", 
		"-v", "quiet", 
		"-print_format", "csv=p=0", 
		"-show_entries", "format=duration", 
		videoPath)
	
	output, err := cmd.Output()
	if err != nil {
		// 如果获取失败，返回默认值
		return 10.0, nil
	}
	
	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 10.0, nil
	}
	
	return duration, nil
}

// runFFmpegExtractFrame 运行FFmpeg命令提取帧
func runFFmpegExtractFrame(inputPath, timeArg, outputPath string) error {
	// 检查是否安装了FFmpeg
	if !isFFmpegInstalled() {
		return fmt.Errorf("此功能需要FFmpeg支持。\n\n安装方法：\n- macOS: brew install ffmpeg\n- Ubuntu: sudo apt install ffmpeg\n- Windows: 从 https://ffmpeg.org/download.html 下载\n\n安装完成后请重试。")
	}
	
	fmt.Printf("⚡ 正在提取帧 (时间点: %s)...\n", timeArg)
	
	// 构建FFmpeg命令
	// ffmpeg -i input.mp4 -ss 00:00:10 -vframes 1 -q:v 2 -y output.jpg
	cmd := exec.Command("ffmpeg",
		"-i", inputPath,
		"-ss", timeArg,
		"-vframes", "1",
		"-q:v", "2",
		"-y", // 覆盖输出文件
		outputPath,
	)
	
	// 执行命令
	if verbose {
		fmt.Printf("执行命令: %s\n", cmd.String())
	}
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg执行失败: %v\n输出: %s", err, string(output))
	}
	
	// 检查输出文件是否创建成功
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return fmt.Errorf("帧提取失败，未生成输出文件")
	}
	
	return nil
}

// isFFmpegInstalled 检查是否安装了FFmpeg
func isFFmpegInstalled() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

// timeNow 获取当前时间 (为了方便测试可以mock)
func timeNow() timeInterface {
	return realTime{}
}

type timeInterface interface {
	Format(layout string) string
}

type realTime struct{}

func (realTime) Format(layout string) string {
	return time.Now().Format(layout)
}
