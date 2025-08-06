package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"caton2video/service"
	"github.com/spf13/cobra"
)

var (
	angleImagePath string
	anglePrompts   []string
	angleOutputDir string
)

// generateAnglesCmd 生成不同角度图片的命令
var generateAnglesCmd = &cobra.Command{
	Use:   "generate-angles",
	Short: "基于图片生成正面、侧面、背面的图片",
	RunE: func(cmd *cobra.Command, args []string) error {
		if angleImagePath == "" {
			return fmt.Errorf("请提供图片路径")
		}
		if len(anglePrompts) == 0 {
			return fmt.Errorf("请提供提示词列表")
		}
		if angleOutputDir == "" {
			angleOutputDir = "./output"
		}
		if err := os.MkdirAll(angleOutputDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %v", err)
		}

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

		// 如果是本地图片，先上传到COS
		var imageURL string
		if strings.HasPrefix(angleImagePath, "http://") || strings.HasPrefix(angleImagePath, "https://") {
			imageURL = angleImagePath
		} else {
			// 检查文件是否存在
			if _, err := os.Stat(angleImagePath); os.IsNotExist(err) {
				return fmt.Errorf("图片文件不存在: %s", angleImagePath)
			}
			
			fmt.Printf("📤 上传图片到云存储...\n")
			imageURL, err = uploadImage(cosSvc, angleImagePath)
			if err != nil {
				return fmt.Errorf("上传图片失败: %v", err)
			}
		}

		// 逐个生成图片
		for i, prompt := range anglePrompts {
			fmt.Printf("\n🎨 生成第 %d/%d 张图片...\n", i+1, len(anglePrompts))
			outputPath := filepath.Join(angleOutputDir, fmt.Sprintf("angle_%d.jpg", i+1))
			if err := generateImage(image2videoSvc, imageURL, prompt, outputPath); err != nil {
				return fmt.Errorf("生成第 %d 张图片失败: %v", i+1, err)
			}
			fmt.Printf("✅ 图片已生成: %s\n", outputPath)
		}

		fmt.Printf("🎉 所有图片生成完成!\n")
		return nil
	},
}

func init() {
	generateAnglesCmd.Flags().StringVarP(&angleImagePath, "image", "i", "", "输入图片路径")
	generateAnglesCmd.Flags().StringSliceVarP(&anglePrompts, "prompts", "p", nil, "提示词列表，用逗号分隔")
	generateAnglesCmd.Flags().StringVarP(&angleOutputDir, "output", "o", "", "输出目录")
	rootCmd.AddCommand(generateAnglesCmd)
}

// generateImage 基于图片和提示词生成新图片
func generateImage(image2videoSvc *service.Image2VideoService, imagePath, prompt, outputPath string) error {
	fmt.Printf("⏳ 正在生成图片: %s\n", prompt)
	response, err := image2videoSvc.CreateTask(prompt, imagePath, "1080P", false)
	if err != nil {
		return fmt.Errorf("创建任务失败: %v", err)
	}

	fmt.Printf("任务已创建，ID: %s\n", response.Output.TaskID)
	fmt.Printf("等待任务完成...\n")
	queryResp, err := image2videoSvc.WaitForTaskCompletion(response.Output.TaskID, 10*time.Minute)
	if err != nil {
		return fmt.Errorf("任务完成失败: %v", err)
	}

	videoURL := queryResp.Output.VideoURL

	fmt.Printf("任务完成，下载图片...\n")
	_, err = downloadFile(videoURL, filepath.Dir(outputPath), FileTypeImage, filepath.Base(outputPath))
	if err != nil {
		return fmt.Errorf("下载图片失败: %v", err)
	}

	return nil
}
