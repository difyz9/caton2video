/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	editImagePath    string
	prompt          string
	numImages       int
	outputDirEdit   string
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "image-edit",
	Short: "图像风格编辑",
	Long:  "上传图片到COS并进行图像风格编辑处理",
	Example: `  img2cton image-edit -i house.jpg -p "把房子变成木板风格"
  img2cton image-edit --image building.png --prompt "转换为卡通风格" --num 2`,
	RunE: runImageEdit,
}

func init() {
	rootCmd.AddCommand(editCmd)

	// 图像编辑命令标志  
	editCmd.Flags().StringVarP(&editImagePath, "image", "i", "", "图片文件路径 (必需)")
	editCmd.Flags().StringVarP(&prompt, "prompt", "p", "", "编辑提示词 (必需)")
	editCmd.Flags().IntVarP(&numImages, "num", "n", 1, "生成图片数量 (默认: 1)")
	editCmd.Flags().StringVar(&outputDirEdit, "output", "./output", "图片保存目录 (默认: ./output)")
	editCmd.MarkFlagRequired("image")
	editCmd.MarkFlagRequired("prompt")
}

// 执行图像编辑
func runImageEdit(cmd *cobra.Command, args []string) error {
	// 加载配置
	if err := loadConfig(); err != nil {
		return err
	}
	
	// 验证环境变量
	if err := validateEnvironment(); err != nil {
		return err
	}
	
	// 创建服务
	_, imageEditSvc, _, _, cosSvc, err := createServices()
	if err != nil {
		return err
	}
	
	// 上传图片
	imageURL, err := uploadImage(cosSvc, editImagePath)
	if err != nil {
		return err
	}
	
	// 创建图像编辑任务
	fmt.Printf("\n开始创建图像编辑任务...\n")
	fmt.Printf("提示词: %s\n", prompt)
	fmt.Printf("生成数量: %d\n", numImages)
	
	createResp, err := imageEditSvc.CreateImageEditTask("stylization_local", prompt, imageURL, numImages)
	if err != nil {
		return fmt.Errorf("创建任务失败: %v", err)
	}
	
	taskID := createResp.Output.TaskID
	fmt.Printf("✅ 任务创建成功!\n")
	fmt.Printf("任务ID: %s\n", taskID)
	if verbose {
		fmt.Printf("请求ID: %s\n", createResp.RequestID)
	}
	
	// 轮询任务状态并默认下载
	return pollTaskStatusWithDownload(imageEditSvc.GetTaskStatus, taskID, outputDirEdit, true)
}
