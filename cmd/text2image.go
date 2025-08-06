/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	textPrompt         string
	imageSize          string
	numGenImages       int
	outputDirText2Image string
)

// text2imageCmd represents the text2image command
var text2imageCmd = &cobra.Command{
	Use:   "text2image",
	Short: "文本转图片",
	Long:  "根据文本描述生成图片",
	Example: `  img2cton text2image -p "一只可爱的小猫" -s "1024*1024" -n 2
  img2cton text2image --prompt "美丽的风景画" --size "512*512" --num 1`,
	RunE: runText2Image,
}

func init() {
	rootCmd.AddCommand(text2imageCmd)

	// 文本转图片命令标志
	text2imageCmd.Flags().StringVarP(&textPrompt, "prompt", "p", "", "文本描述提示词 (必需)")
	text2imageCmd.Flags().StringVarP(&imageSize, "size", "s", "1024*1024", "图片尺寸 (默认: 1024*1024)")
	text2imageCmd.Flags().IntVarP(&numGenImages, "num", "n", 1, "生成图片数量 (默认: 1)")
	text2imageCmd.Flags().StringVar(&outputDirText2Image, "output", "./output", "图片保存目录 (默认: ./output)")
	text2imageCmd.MarkFlagRequired("prompt")
}

// 执行文本转图片
func runText2Image(cmd *cobra.Command, args []string) error {
	// 加载配置
	if err := loadConfig(); err != nil {
		return err
	}
	
	// 验证环境变量
	if err := validateEnvironment(); err != nil {
		return err
	}
	
	// 创建服务
	_, _, text2imageSvc, _, _, err := createServices()
	if err != nil {
		return err
	}
	
	// 生成图片
	fmt.Printf("\n开始创建文本转图片任务...\n")
	fmt.Printf("提示词: %s\n", textPrompt)
	fmt.Printf("图片尺寸: %s\n", imageSize)
	fmt.Printf("生成数量: %d\n", numGenImages)
	
	queryResp, err := text2imageSvc.GenerateImages(textPrompt, imageSize, numGenImages)
	if err != nil {
		return fmt.Errorf("生成图片失败: %v", err)
	}
	
	fmt.Printf("\n🎉 任务完成!\n")
	if len(queryResp.Output.Results) > 0 {
		fmt.Println("生成的图片URL:")
		for idx, result := range queryResp.Output.Results {
			fmt.Printf("  %d. %s\n", idx+1, result.URL)
		}
		
		// 默认下载图片到本地
		fmt.Printf("\n📥 开始下载图片到本地...\n")
		var downloadedFiles []string
		
		for i, result := range queryResp.Output.Results {
			fmt.Printf("正在下载第 %d/%d 张图片...\n", i+1, len(queryResp.Output.Results))
			
			filePath, err := downloadFile(result.URL, outputDirText2Image, FileTypeImage, "text2image")
			if err != nil {
				fmt.Printf("❌ 下载第 %d 张图片失败: %v\n", i+1, err)
				continue
			}
			
			downloadedFiles = append(downloadedFiles, filePath)
			fmt.Printf("✅ 图片已保存: %s\n", filePath)
		}
		
		if len(downloadedFiles) > 0 {
			fmt.Printf("\n📁 图片下载完成，共 %d 张\n", len(downloadedFiles))
		}
	}
	
	return nil
}
