package cmd

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"caton2video/service"

	"github.com/joho/godotenv"
)

// 加载配置
func loadConfig() error {
	if configFile != "" {
		if err := godotenv.Load(configFile); err != nil {
			return fmt.Errorf("加载配置文件失败 %s: %v", configFile, err)
		}
	} else {
		if err := godotenv.Load(); err != nil {
			if verbose {
				log.Println("未找到.env文件，使用系统环境变量")
			}
		}
	}
	return nil
}

// 验证环境变量
func validateEnvironment() error {
	if os.Getenv("DASHSCOPE_API_KEY") == "" {
		return fmt.Errorf("请设置DASHSCOPE_API_KEY环境变量")
	}
	return nil
}

// 创建服务实例
func createServices() (*service.StyleRepaintService, *service.ImageEditService, *service.Text2ImageService, *service.Image2VideoService, *service.COSService, error) {
	apiKey := os.Getenv("DASHSCOPE_API_KEY")
	
	// 创建DashScope服务
	styleRepaintSvc := service.NewStyleRepaintService(apiKey)
	imageEditSvc := service.NewImageEditService(apiKey)
	text2imageSvc := service.NewText2ImageService(apiKey)
	image2videoSvc := service.NewImage2VideoService(apiKey)
	
	// 创建COS服务
	cosConfig := service.LoadCOSConfigFromEnv()
	cosSvc, err := service.NewCOSService(cosConfig)
	if err != nil {
		return nil, nil, nil, nil, nil, fmt.Errorf("创建COS服务失败: %v", err)
	}
	
	return styleRepaintSvc, imageEditSvc, text2imageSvc, image2videoSvc, cosSvc, nil
}

// 上传图片并获取URL
func uploadImage(cosSvc *service.COSService, imagePath string) (string, error) {
	if verbose {
		fmt.Printf("正在上传图片: %s\n", imagePath)
	}
	
	imageURL, err := cosSvc.UploadImage(imagePath)
	if err != nil {
		return "", fmt.Errorf("上传图片失败: %v", err)
	}
	
	fmt.Printf("✅ 图片上传成功: %s\n", imageURL)
	return imageURL, nil
}

// 轮询任务状态
func pollTaskStatus(getStatusFunc func(string) (*service.TaskStatusResponse, error), taskID string) error {
	fmt.Println("\n开始查询任务状态...")
	
	maxAttempts := 30
	interval := 10 * time.Second
	
	for i := 0; i < maxAttempts; i++ {
		if verbose {
			fmt.Printf("第%d次查询任务状态...\n", i+1)
		} else {
			fmt.Print(".")
		}
		
		statusResp, err := getStatusFunc(taskID)
		if err != nil {
			if verbose {
				fmt.Printf("查询失败: %v\n", err)
			}
			time.Sleep(interval)
			continue
		}
		
		switch statusResp.Output.TaskStatus {
		case "SUCCEEDED":
			fmt.Printf("\n🎉 任务完成!\n")
			if len(statusResp.Output.Results) > 0 {
				fmt.Println("生成的图片URL:")
				for idx, result := range statusResp.Output.Results {
					fmt.Printf("  %d. %s\n", idx+1, result.URL)
				}
			}
			return nil
			
		case "FAILED":
			return fmt.Errorf("\n❌ 任务失败")
			
		case "PENDING", "RUNNING":
			if verbose {
				fmt.Printf("任务状态: %s，等待%v后再次查询...\n", statusResp.Output.TaskStatus, interval)
			}
			time.Sleep(interval)
			
		default:
			if verbose {
				fmt.Printf("未知状态: %s\n", statusResp.Output.TaskStatus)
			}
			time.Sleep(interval)
		}
	}
	
	return fmt.Errorf("\n⏰ 查询超时，请稍后手动查询任务ID: %s", taskID)
}

// pollTaskStatusWithDownload 轮询任务状态并支持下载
func pollTaskStatusWithDownload(getStatusFunc func(string) (*service.TaskStatusResponse, error), taskID, outputDir string, enableDownload bool) error {
	fmt.Println("\n开始查询任务状态...")
	
	maxAttempts := 30
	interval := 10 * time.Second
	
	for i := 0; i < maxAttempts; i++ {
		if verbose {
			fmt.Printf("第%d次查询任务状态...\n", i+1)
		} else {
			fmt.Print(".")
		}
		
		statusResp, err := getStatusFunc(taskID)
		if err != nil {
			if verbose {
				fmt.Printf("查询失败: %v\n", err)
			}
			time.Sleep(interval)
			continue
		}
		
		switch statusResp.Output.TaskStatus {
		case "SUCCEEDED":
			fmt.Printf("\n🎉 任务完成!\n")
			if len(statusResp.Output.Results) > 0 {
				fmt.Println("生成的图片URL:")
				for idx, result := range statusResp.Output.Results {
					fmt.Printf("  %d. %s\n", idx+1, result.URL)
				}
				
				// 如果启用下载功能，则下载图片
				if enableDownload {
					fmt.Println("\n开始下载图片...")
					downloadedFiles, err := downloadImages(statusResp.Output.Results, outputDir)
					if err != nil {
						fmt.Printf("下载过程中出现错误: %v\n", err)
					}
					
					if len(downloadedFiles) > 0 {
						fmt.Printf("\n📁 图片下载完成，共 %d 张:\n", len(downloadedFiles))
						for i, file := range downloadedFiles {
							fmt.Printf("  %d. %s\n", i+1, file)
						}
					} else {
						fmt.Println("\n⚠️ 没有图片下载成功")
					}
				}
			}
			return nil
			
		case "FAILED":
			return fmt.Errorf("\n❌ 任务失败")
			
		case "PENDING", "RUNNING":
			if verbose {
				fmt.Printf("任务状态: %s，等待%v后再次查询...\n", statusResp.Output.TaskStatus, interval)
			}
			time.Sleep(interval)
			
		default:
			if verbose {
				fmt.Printf("未知状态: %s\n", statusResp.Output.TaskStatus)
			}
			time.Sleep(interval)
		}
	}
	
	return fmt.Errorf("\n⏰ 查询超时，请稍后手动查询任务ID: %s", taskID)
}

// FileType 文件类型枚举
type FileType string

const (
	FileTypeImage FileType = "image"
	FileTypeVideo FileType = "video"
	FileTypeAuto  FileType = "auto"
)

// downloadFile 通用文件下载函数
func downloadFile(fileURL, outputDir string, fileType FileType, customPrefix string) (string, error) {
	if outputDir == "" {
		outputDir = "./output"
	}
	
	// 创建输出目录
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("创建输出目录失败: %v", err)
	}
	
	// 发送HTTP请求下载文件
	resp, err := http.Get(fileURL)
	if err != nil {
		return "", fmt.Errorf("下载文件失败: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载文件失败，状态码: %d", resp.StatusCode)
	}
	
	// 根据Content-Type或URL扩展名判断文件类型
	var extension string
	if fileType == FileTypeAuto {
		extension = detectFileExtension(fileURL, resp.Header.Get("Content-Type"))
	} else {
		extension = getExtensionByType(fileType)
	}
	
	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	prefix := customPrefix
	if prefix == "" {
		prefix = getDefaultPrefix(fileType, extension)
	}
	filename := fmt.Sprintf("%s_%s%s", prefix, timestamp, extension)
	fullPath := filepath.Join(outputDir, filename)
	
	// 创建本地文件
	file, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("创建本地文件失败: %v", err)
	}
	defer file.Close()
	
	// 复制文件数据到本地文件
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}
	
	return fullPath, nil
}

// detectFileExtension 检测文件扩展名
func detectFileExtension(fileURL, contentType string) string {
	// 首先尝试从URL获取扩展名
	if ext := path.Ext(fileURL); ext != "" {
		return ext
	}
	
	// 根据Content-Type判断
	switch {
	case strings.Contains(contentType, "image/jpeg"), strings.Contains(contentType, "image/jpg"):
		return ".jpg"
	case strings.Contains(contentType, "image/png"):
		return ".png"
	case strings.Contains(contentType, "image/gif"):
		return ".gif"
	case strings.Contains(contentType, "image/webp"):
		return ".webp"
	case strings.Contains(contentType, "video/mp4"):
		return ".mp4"
	case strings.Contains(contentType, "video/avi"):
		return ".avi"
	case strings.Contains(contentType, "video/mov"):
		return ".mov"
	default:
		return ".jpg" // 默认为jpg
	}
}

// getExtensionByType 根据文件类型获取默认扩展名
func getExtensionByType(fileType FileType) string {
	switch fileType {
	case FileTypeImage:
		return ".jpg"
	case FileTypeVideo:
		return ".mp4"
	default:
		return ".jpg"
	}
}

// getDefaultPrefix 获取默认文件前缀
func getDefaultPrefix(fileType FileType, extension string) string {
	switch fileType {
	case FileTypeVideo:
		return "video"
	case FileTypeImage:
		return "image"
	default:
		// 根据扩展名判断
		if strings.Contains(extension, "mp4") || strings.Contains(extension, "avi") || strings.Contains(extension, "mov") {
			return "video"
		}
		return "image"
	}
}

// downloadImage 下载图片到本地 (保持向后兼容)
func downloadImage(imageURL, outputDir string) (string, error) {
	return downloadFile(imageURL, outputDir, FileTypeImage, "img2cton")
}

// downloadVideoFile 下载视频到本地 (保持向后兼容)
func downloadVideoFile(videoURL, outputDir string) (string, error) {
	return downloadFile(videoURL, outputDir, FileTypeVideo, "video")
}

// downloadImages 批量下载图片
func downloadImages(results []struct {
	URL string `json:"url"`
}, outputDir string) ([]string, error) {
	var downloadedFiles []string
	
	for i, result := range results {
		if verbose {
			fmt.Printf("正在下载第 %d/%d 张图片...\n", i+1, len(results))
		}
		
		filePath, err := downloadImage(result.URL, outputDir)
		if err != nil {
			fmt.Printf("下载第 %d 张图片失败: %v\n", i+1, err)
			continue
		}
		
		downloadedFiles = append(downloadedFiles, filePath)
		fmt.Printf("✅ 图片已保存: %s\n", filePath)
	}
	
	return downloadedFiles, nil
}
