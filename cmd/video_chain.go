/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"caton2video/service"
	"github.com/spf13/cobra"
)

var (
	chainImagePath   string
	chainPrompts     []string
	chainPromptsFile string
	chainResolution  string
	chainOutput      string
	chainKeepFrames  bool
	chainKeepVideos  bool
)

// videoChainCmd represents the video-chain command
var videoChainCmd = &cobra.Command{
	Use:   "video-chain",
	Short: "链式视频生成",
	Long: `根据一张起始图片和一系列提示词，生成连续的视频片段并合并成完整视频。
每个视频片段的最后一帧会作为下一个视频片段的起始图片，形成连续的视频故事。`,
	Example: `  # 使用多个提示词生成链式视频
  img2cton video-chain -i start.jpg -p "人物开始走路,人物加速奔跑,人物跳跃过障碍"

  # 从文件读取提示词列表
  img2cton video-chain -i start.jpg --prompts-file prompts.txt

  # 指定输出文件名和分辨率
  img2cton video-chain -i start.jpg -p "场景1,场景2,场景3" --output final_video.mp4 -r 480P

  # 保留中间生成的帧图片和视频片段
  img2cton video-chain -i start.jpg -p "动作1,动作2" --keep-frames --keep-videos`,
	RunE: runVideoChain,
}

func init() {
	rootCmd.AddCommand(videoChainCmd)

	// 链式视频生成命令标志
	videoChainCmd.Flags().StringVarP(&chainImagePath, "image", "i", "", "起始图片文件路径或URL (必需)")
	videoChainCmd.Flags().StringSliceVarP(&chainPrompts, "prompts", "p", []string{}, "提示词列表，用逗号分隔 (必需)")
	videoChainCmd.Flags().StringVar(&chainPromptsFile, "prompts-file", "", "包含提示词列表的文件路径（每行一个提示词）")
	videoChainCmd.Flags().StringVarP(&chainResolution, "resolution", "r", "1080P", "视频分辨率 (默认: 1080P, 支持: 1080P, 480P)")
	videoChainCmd.Flags().StringVar(&chainOutput, "output", "", "最终合并视频的文件名 (默认: chain_video_时间戳.mp4)")
	videoChainCmd.Flags().BoolVar(&chainKeepFrames, "keep-frames", false, "保留中间生成的帧图片")
	videoChainCmd.Flags().BoolVar(&chainKeepVideos, "keep-videos", false, "保留中间生成的视频片段")
	
	// 至少需要指定图片和提示词之一
	videoChainCmd.MarkFlagRequired("image")
}

// 执行链式视频生成
func runVideoChain(cmd *cobra.Command, args []string) error {
	// 加载配置
	if err := loadConfig(); err != nil {
		return err
	}
	
	// 验证环境变量
	if err := validateEnvironment(); err != nil {
		return err
	}
	
	// 获取提示词列表
	prompts, err := getPromptsList()
	if err != nil {
		return err
	}
	
	if len(prompts) == 0 {
		return fmt.Errorf("请提供至少一个提示词")
	}
	
	// 验证分辨率
	if !isValidVideoResolution(chainResolution) {
		return fmt.Errorf("无效的分辨率格式: %s，支持的格式: 1080P, 480P", chainResolution)
	}
	
	// 创建服务
	_, _, _, image2videoSvc, cosSvc, err := createServices()
	if err != nil {
		return err
	}
	
	// 创建工作目录
	workDir := "./temp_chain"
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return fmt.Errorf("创建工作目录失败: %v", err)
	}
	
	// 如果不保留中间文件，最后清理工作目录
	if !chainKeepFrames && !chainKeepVideos {
		defer os.RemoveAll(workDir)
	}
	
	fmt.Printf("\n🎬 开始链式视频生成...\n")
	fmt.Printf("起始图片: %s\n", chainImagePath)
	fmt.Printf("提示词数量: %d\n", len(prompts))
	fmt.Printf("分辨率: %s\n", chainResolution)
	fmt.Printf("工作目录: %s\n", workDir)
	
	// 处理起始图片
	currentImagePath, err := prepareStartImage(chainImagePath, cosSvc, workDir)
	if err != nil {
		return fmt.Errorf("准备起始图片失败: %v", err)
	}
	
	var videoSegments []string
	var frameImages []string
	
	// 逐个生成视频片段
	for i, prompt := range prompts {
		fmt.Printf("\n🎥 生成第 %d/%d 个视频片段...\n", i+1, len(prompts))
		fmt.Printf("当前图片: %s\n", currentImagePath)
		fmt.Printf("提示词: %s\n", prompt)
		
		// 生成视频
		videoPath, err := generateVideoSegment(image2videoSvc, currentImagePath, prompt, chainResolution, workDir, i+1)
		if err != nil {
			return fmt.Errorf("生成第 %d 个视频片段失败: %v", i+1, err)
		}
		
		videoSegments = append(videoSegments, videoPath)
		fmt.Printf("✅ 视频片段已生成: %s\n", videoPath)
		
		// 如果不是最后一个提示词，提取最后一帧作为下一个视频的起始图片
		if i < len(prompts)-1 {
			fmt.Printf("⚡ 提取视频最后一帧...")
			framePath, err := extractLastFrame(videoPath, workDir, i+1)
			if err != nil {
				return fmt.Errorf("提取第 %d 个视频的最后一帧失败: %v", i+1, err)
			}
			
			frameImages = append(frameImages, framePath)
			
			// 上传提取的帧到COS
			frameURL, err := uploadImageToCOS(cosSvc, framePath)
			if err != nil {
				return fmt.Errorf("上传第 %d 个帧图片失败: %v", i+1, err)
			}
			
			currentImagePath = frameURL
			fmt.Printf("✅ 帧图片已提取并上传: %s\n", currentImagePath)
		}
	}
	
	// 合并所有视频片段
	fmt.Printf("\n🔗 合并所有视频片段...\n")
	finalVideoPath, err := mergeVideoSegments(videoSegments, workDir)
	if err != nil {
		return fmt.Errorf("合并视频失败: %v", err)
	}
	
	// 移动到最终输出位置
	outputPath := chainOutput
	if outputPath == "" {
		timestamp := time.Now().Format("20060102_150405")
		outputPath = fmt.Sprintf("./output/chain_video_%s.mp4", timestamp)
	}
	
	// 确保输出目录存在
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}
	
	// 复制最终视频到输出位置
	if err := copyFile(finalVideoPath, outputPath); err != nil {
		return fmt.Errorf("保存最终视频失败: %v", err)
	}
	
	fmt.Printf("\n🎉 链式视频生成完成!\n")
	fmt.Printf("✅ 最终视频已保存: %s\n", outputPath)
	fmt.Printf("📊 统计信息:\n")
	fmt.Printf("  - 视频片段数: %d\n", len(videoSegments))
	fmt.Printf("  - 中间帧图片数: %d\n", len(frameImages))
	
	// 处理中间文件
	if chainKeepVideos {
		fmt.Printf("📁 视频片段已保留在: %s\n", workDir)
	}
	if chainKeepFrames {
		fmt.Printf("🖼️ 帧图片已保留在: %s\n", workDir)
	}
	
	return nil
}

// getPromptsList 获取提示词列表
func getPromptsList() ([]string, error) {
	var prompts []string
	
	// 优先从文件读取
	if chainPromptsFile != "" {
		filePrompts, err := readPromptsFromFile(chainPromptsFile)
		if err != nil {
			return nil, fmt.Errorf("读取提示词文件失败: %v", err)
		}
		prompts = append(prompts, filePrompts...)
	}
	
	// 然后添加命令行参数中的提示词
	prompts = append(prompts, chainPrompts...)
	
	// 清理和验证提示词
	var cleanPrompts []string
	for _, prompt := range prompts {
		prompt = strings.TrimSpace(prompt)
		if prompt != "" {
			cleanPrompts = append(cleanPrompts, prompt)
		}
	}
	
	return cleanPrompts, nil
}

// readPromptsFromFile 从文件读取提示词列表
func readPromptsFromFile(filename string) ([]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	
	lines := strings.Split(string(content), "\n")
	var prompts []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过空行和注释行
		if line != "" && !strings.HasPrefix(line, "#") {
			prompts = append(prompts, line)
		}
	}
	
	return prompts, nil
}

// generateVideoSegment 生成单个视频片段
func generateVideoSegment(image2videoSvc interface{}, imagePath, prompt, resolution, workDir string, segmentIndex int) (string, error) {
	// 类型断言，获取实际的服务接口
	svc, ok := image2videoSvc.(*service.Image2VideoService)
	if !ok {
		return "", fmt.Errorf("无效的视频服务类型")
	}
	
	fmt.Printf("⏳ 正在生成视频片段 %d...\n", segmentIndex)
	
	// 如果是本地图片，需要上传到COS
	var imageURL string
	if isURL(imagePath) {
		imageURL = imagePath
	} else {
		// 这里需要上传到COS，但为了简化，直接使用本地路径
		// 实际应该调用 cosSvc.UploadImage(imagePath)
		imageURL = imagePath
	}
	
	// 生成视频
	queryResp, err := svc.GenerateVideo(prompt, imageURL, resolution, false)
	if err != nil {
		return "", fmt.Errorf("生成视频失败: %v", err)
	}
	
	if queryResp.Output.VideoURL == "" {
		return "", fmt.Errorf("生成的视频URL为空")
	}
	
	// 下载生成的视频到工作目录
	fmt.Printf("📥 下载视频片段到本地...\n")
	
	downloadedPath, err := downloadFile(queryResp.Output.VideoURL, workDir, FileTypeVideo, fmt.Sprintf("segment_%d", segmentIndex))
	if err != nil {
		return "", fmt.Errorf("下载视频失败: %v", err)
	}
	
	return downloadedPath, nil
}

// extractLastFrame 提取视频的最后一帧
func extractLastFrame(videoPath, workDir string, segmentIndex int) (string, error) {
	// 使用之前实现的帧提取功能
	return extractVideoFrame(videoPath, "last", workDir)
}

// mergeVideoSegments 合并多个视频片段
func mergeVideoSegments(videoSegments []string, workDir string) (string, error) {
	if len(videoSegments) == 0 {
		return "", fmt.Errorf("没有视频片段可合并")
	}
	
	if len(videoSegments) == 1 {
		return videoSegments[0], nil
	}
	
	// 检查FFmpeg是否可用
	if !isFFmpegInstalled() {
		return "", fmt.Errorf("视频合并需要FFmpeg支持。\n\n安装方法：\n- macOS: brew install ffmpeg\n- Ubuntu: sudo apt install ffmpeg\n- Windows: 从 https://ffmpeg.org/download.html 下载")
	}
	
	// 创建FFmpeg输入文件列表
	listFile := filepath.Join(workDir, "filelist.txt")
	var listContent strings.Builder
	
	for _, segment := range videoSegments {
		// 使用绝对路径以避免路径问题
		absPath, err := filepath.Abs(segment)
		if err != nil {
			absPath = segment
		}
		listContent.WriteString(fmt.Sprintf("file '%s'\n", absPath))
	}
	
	if err := os.WriteFile(listFile, []byte(listContent.String()), 0644); err != nil {
		return "", fmt.Errorf("创建文件列表失败: %v", err)
	}
	
	// 输出文件路径
	outputPath := filepath.Join(workDir, "merged_video.mp4")
	
	// 执行FFmpeg合并命令
	// ffmpeg -f concat -safe 0 -i filelist.txt -c copy output.mp4
	fmt.Printf("⚡ 正在合并 %d 个视频片段...\n", len(videoSegments))
	
	cmd := exec.Command("ffmpeg",
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-c", "copy",
		"-y", // 覆盖输出文件
		outputPath,
	)
	
	if verbose {
		fmt.Printf("执行命令: %s\n", cmd.String())
	}
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("FFmpeg合并失败: %v\n输出: %s", err, string(output))
	}
	
	// 检查输出文件是否创建成功
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return "", fmt.Errorf("视频合并失败，未生成输出文件")
	}
	
	fmt.Printf("✅ 视频合并完成\n")
	return outputPath, nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	
	return os.WriteFile(dst, content, 0644)
}

// isValidVideoResolution 验证视频分辨率
func isValidVideoResolution(resolution string) bool {
	validResolutions := []string{"1080P", "480P"}
	for _, valid := range validResolutions {
		if resolution == valid {
			return true
		}
	}
	return false
}

// prepareStartImage 准备起始图片，如果是本地文件则上传到COS
func prepareStartImage(imagePath string, cosSvc *service.COSService, workDir string) (string, error) {
	// 检查是否是URL
	if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
		return imagePath, nil
	}
	
	// 检查本地文件是否存在
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return "", fmt.Errorf("图片文件不存在: %s", imagePath)
	}
	
	fmt.Printf("📤 上传起始图片到云存储...\n")
	
	// 上传到COS
	imageURL, err := uploadImageToCOS(cosSvc, imagePath)
	if err != nil {
		return "", fmt.Errorf("上传起始图片失败: %v", err)
	}
	
	fmt.Printf("✅ 起始图片已上传: %s\n", imageURL)
	return imageURL, nil
}

// uploadImageToCOS 上传图片到腾讯云COS
func uploadImageToCOS(cosSvc *service.COSService, imagePath string) (string, error) {
	// 上传到COS
	imageURL, err := cosSvc.UploadImage(imagePath)
	if err != nil {
		return "", fmt.Errorf("上传图片到COS失败: %v", err)
	}
	
	return imageURL, nil
}
