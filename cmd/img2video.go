/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	img2videoImagePath string
	videoPrompt       string
	videoResolution   string
	promptExtend      bool
	outputDirVideo    string
)

// img2videoCmd represents the img2video command
var img2videoCmd = &cobra.Command{
	Use:   "img2video",
	Short: "图片转视频",
	Long:  "根据图片和文本描述生成视频",
	Example: `  img2cton img2video -i photo.jpg -p "让图片中的人物动起来" -r "1080P"
  img2cton img2video --image landscape.png --prompt "添加流动的水" --resolution "480P" --extend`,
	RunE: runImg2Video,
}

func init() {
	rootCmd.AddCommand(img2videoCmd)

	// 图片转视频命令标志
	img2videoCmd.Flags().StringVarP(&img2videoImagePath, "image", "i", "", "图片文件路径或URL (必需)")
	img2videoCmd.Flags().StringVarP(&videoPrompt, "prompt", "p", "", "视频生成提示词 (必需)")
	img2videoCmd.Flags().StringVarP(&videoResolution, "resolution", "r", "1080P", "视频分辨率 (默认: 1080P, 支持: 1080P, 480P)")
	img2videoCmd.Flags().BoolVar(&promptExtend, "extend", false, "是否启用提示词扩展 (默认: false)")
	img2videoCmd.Flags().StringVar(&outputDirVideo, "output", "./output", "视频保存目录 (默认: ./output)")
	img2videoCmd.MarkFlagRequired("image")
	img2videoCmd.MarkFlagRequired("prompt")
}

// 执行图片转视频
func runImg2Video(cmd *cobra.Command, args []string) error {
	// 加载配置
	if err := loadConfig(); err != nil {
		return err
	}
	
	// 验证环境变量
	if err := validateEnvironment(); err != nil {
		return err
	}
	
	// 创建服务
	_, _, _, image2videoSvc, cosSvc, err := createServices()
	if err != nil {
		return err
	}
	
	var imgURL string
	
	// 检查是否为本地文件，如果是则上传到COS
	if isLocalFile(img2videoImagePath) {
		// 上传图片到COS获取URL
		uploadedURL, err := uploadImage(cosSvc, img2videoImagePath)
		if err != nil {
			return err
		}
		imgURL = uploadedURL
	} else {
		// 直接使用提供的URL
		imgURL = img2videoImagePath
	}
	
	// 生成视频
	fmt.Printf("\n开始创建图片转视频任务...\n")
	fmt.Printf("图片URL: %s\n", imgURL)
	fmt.Printf("提示词: %s\n", videoPrompt)
	fmt.Printf("分辨率: %s\n", videoResolution)
	fmt.Printf("提示词扩展: %t\n", promptExtend)
	
	// 验证分辨率格式
	if !isValidResolution(videoResolution) {
		return fmt.Errorf("无效的分辨率格式: %s，支持的格式: 1080P, 480P", videoResolution)
	}
	
	// 提示用户视频生成可能需要较长时间
	fmt.Printf("\n⏳ 视频生成可能需要5-10分钟，请耐心等待...\n")
	
	queryResp, err := image2videoSvc.GenerateVideo(videoPrompt, imgURL, videoResolution, promptExtend)
	if err != nil {
		// 提供更友好的错误提示
		if contains(err.Error(), "任务失败") {
			fmt.Printf("\n❌ 视频生成失败，可能的原因：\n")
			fmt.Printf("1. 图片内容不适合生成视频（如纯文字图片、抽象图形等）\n")
			fmt.Printf("2. 提示词包含不适当内容或格式不正确\n")
			fmt.Printf("3. 图片分辨率或格式不符合要求\n")
			fmt.Printf("4. API服务暂时不可用\n")
			fmt.Printf("\n建议：\n")
			fmt.Printf("- 使用包含明确主体（人物、动物、物体）的图片\n")
			fmt.Printf("- 使用简洁明确的中文提示词\n")
			fmt.Printf("- 确保图片清晰且主体突出\n")
		}
		return fmt.Errorf("生成视频失败: %v", err)
	}
	
	fmt.Printf("\n🎉 视频生成完成!\n")
	if queryResp.Output.VideoURL != "" {
		fmt.Printf("视频URL: %s\n", queryResp.Output.VideoURL)
		fmt.Printf("原始提示词: %s\n", queryResp.Output.OrigPrompt)
		fmt.Printf("实际提示词: %s\n", queryResp.Output.ActualPrompt)
		fmt.Printf("视频时长: %d 秒\n", queryResp.Usage.Duration)
		fmt.Printf("提交时间: %s\n", queryResp.Output.SubmitTime)
		fmt.Printf("完成时间: %s\n", queryResp.Output.EndTime)
		
		// 默认下载视频到本地
		fmt.Printf("\n📥 开始下载视频到本地...\n")
		filePath, err := downloadVideoFile(queryResp.Output.VideoURL, outputDirVideo)
		if err != nil {
			fmt.Printf("❌ 下载视频失败: %v\n", err)
		} else {
			fmt.Printf("✅ 视频已保存: %s\n", filePath)
		}
	}
	
	return nil
}

// isLocalFile 检查路径是否为本地文件
func isLocalFile(path string) bool {
	// 简单判断是否为URL
	return !isURL(path)
}

// isURL 检查字符串是否为URL
func isURL(str string) bool {
	return len(str) > 7 && (str[:7] == "http://" || str[:8] == "https://")
}

// isValidResolution 验证分辨率格式
func isValidResolution(resolution string) bool {
	validResolutions := []string{"1080P", "480P"}
	
	for _, valid := range validResolutions {
		if resolution == valid {
			return true
		}
	}
	return false
}

// contains 检查字符串是否包含子串
func contains(str, substr string) bool {
	return strings.Contains(str, substr)
}
