/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"

	"caton2video/service"
	"github.com/spf13/cobra"
)

var (
	keyframeFirstImage  string
	keyframeLastImage   string
	keyframePrompt      string
	keyframeResolution  string
	keyframePromptExtend bool
	keyframeOutput      string
)

// keyframeVideoCmd represents the keyframe-video command
var keyframeVideoCmd = &cobra.Command{
	Use:   "keyframe-video",
	Short: "基于首尾帧生成视频",
	Long: `基于提供的首帧和尾帧图片，生成中间过渡的视频。

这个功能使用阿里云DashScope的wanx2.1-kf2v-plus模型，根据首帧、尾帧和提示词
生成连贯的过渡视频，适合创建具有明确起始和结束状态的动画效果。`,
	Example: `  # 基本用法
  img2cton keyframe-video --first start.jpg --last end.jpg -p "人物从坐着变成站立"

  # 指定分辨率和输出文件名
  img2cton keyframe-video --first first.jpg --last last.jpg -p "花朵盛开过程" -r 720P -o bloom.mp4

  # 启用提示词扩展
  img2cton keyframe-video --first a.jpg --last b.jpg -p "转场动画" --prompt-extend`,
	RunE: runKeyframeVideo,
}

func init() {
	rootCmd.AddCommand(keyframeVideoCmd)

	// 必需参数
	keyframeVideoCmd.Flags().StringVar(&keyframeFirstImage, "first", "", "首帧图片文件路径或URL (必需)")
	keyframeVideoCmd.Flags().StringVar(&keyframeLastImage, "last", "", "尾帧图片文件路径或URL (必需)")
	keyframeVideoCmd.Flags().StringVarP(&keyframePrompt, "prompt", "p", "", "视频生成提示词 (必需)")

	// 可选参数
	keyframeVideoCmd.Flags().StringVarP(&keyframeResolution, "resolution", "r", "720P", "视频分辨率 (720P, 480P)")
	keyframeVideoCmd.Flags().BoolVar(&keyframePromptExtend, "prompt-extend", true, "是否启用提示词扩展")
	keyframeVideoCmd.Flags().StringVarP(&keyframeOutput, "output", "o", "", "输出视频文件名")

	// 标记必需参数
	keyframeVideoCmd.MarkFlagRequired("first")
	keyframeVideoCmd.MarkFlagRequired("last")
	keyframeVideoCmd.MarkFlagRequired("prompt")
}

func runKeyframeVideo(cmd *cobra.Command, args []string) error {
	// 验证环境变量
	if err := validateEnvironment(); err != nil {
		return err
	}

	// 验证分辨率（首尾帧支持不同分辨率）
	if !isValidKeyframeResolution(keyframeResolution) {
		return fmt.Errorf("无效的分辨率格式: %s，支持的格式: 720P, 480P", keyframeResolution)
	}

	// 创建服务
	_, _, _, image2videoSvc, cosSvc, err := createServices()
	if err != nil {
		return err
	}

	fmt.Printf("\n🎬 开始基于首尾帧生成视频...\n")
	fmt.Printf("首帧图片: %s\n", keyframeFirstImage)
	fmt.Printf("尾帧图片: %s\n", keyframeLastImage)
	fmt.Printf("提示词: %s\n", keyframePrompt)
	fmt.Printf("分辨率: %s\n", keyframeResolution)
	fmt.Printf("提示词扩展: %t\n", keyframePromptExtend)

	// 处理首帧图片
	firstFrameURL, err := prepareImageURL(keyframeFirstImage, cosSvc)
	if err != nil {
		return fmt.Errorf("处理首帧图片失败: %v", err)
	}

	// 处理尾帧图片
	lastFrameURL, err := prepareImageURL(keyframeLastImage, cosSvc)
	if err != nil {
		return fmt.Errorf("处理尾帧图片失败: %v", err)
	}

	// 生成视频
	fmt.Printf("\n⏳ 正在生成视频...\n")
	queryResp, err := image2videoSvc.GenerateVideoWithFrames(keyframePrompt, firstFrameURL, lastFrameURL, keyframeResolution, keyframePromptExtend)
	if err != nil {
		return fmt.Errorf("生成视频失败: %v", err)
	}

	if queryResp.Output.VideoURL == "" {
		return fmt.Errorf("生成的视频URL为空")
	}

	// 下载视频
	fmt.Printf("\n📥 下载视频到本地...\n")
	outputFileName := keyframeOutput
	if outputFileName == "" {
		outputFileName = "keyframe_video"
	}

	downloadedPath, err := downloadFile(queryResp.Output.VideoURL, "./output", FileTypeVideo, outputFileName)
	if err != nil {
		return fmt.Errorf("下载视频失败: %v", err)
	}

	fmt.Printf("\n✅ 首尾帧视频生成完成!\n")
	fmt.Printf("📁 保存路径: %s\n", downloadedPath)
	fmt.Printf("🎥 视频时长: %d 秒\n", queryResp.Usage.Duration)

	if verbose {
		fmt.Printf("\n📋 任务详情:\n")
		fmt.Printf("任务ID: %s\n", queryResp.Output.TaskID)
		fmt.Printf("原始提示词: %s\n", queryResp.Output.OrigPrompt)
		if queryResp.Output.ActualPrompt != "" && queryResp.Output.ActualPrompt != queryResp.Output.OrigPrompt {
			fmt.Printf("实际提示词: %s\n", queryResp.Output.ActualPrompt)
		}
	}

	return nil
}

// prepareImageURL 处理图片URL（本地文件需要上传到COS）
func prepareImageURL(imagePath string, cosSvc *service.COSService) (string, error) {
	// 检查是否是URL
	if isURL(imagePath) {
		return imagePath, nil
	}

	// 检查本地文件是否存在
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return "", fmt.Errorf("图片文件不存在: %s", imagePath)
	}

	// 上传到COS
	fmt.Printf("📤 正在上传图片: %s\n", imagePath)
	imageURL, err := cosSvc.UploadImage(imagePath)
	if err != nil {
		return "", fmt.Errorf("上传图片失败: %v", err)
	}

	fmt.Printf("✅ 图片上传成功: %s\n", imageURL)
	return imageURL, nil
}

// isValidKeyframeResolution 验证首尾帧视频分辨率
func isValidKeyframeResolution(resolution string) bool {
	validResolutions := []string{"720P", "480P"}
	for _, valid := range validResolutions {
		if resolution == valid {
			return true
		}
	}
	return false
}
