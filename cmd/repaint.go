/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"strings"

	"caton2video/service"

	"github.com/spf13/cobra"
)

var (
	repaintImagePath string
	styleIndex      int
	listStyles      bool
	showStyleInfo   int
	outputDir       string
)

// repaintCmd represents the repaint command
var repaintCmd = &cobra.Command{
	Use:   "style-repaint",
	Short: "人像风格重绘",
	Long:  "上传图片到COS并进行人像风格重绘处理",
	Example: `  # 查看所有可用风格
  img2cton style-repaint --list-styles

  # 查看特定风格信息
  img2cton style-repaint --style-info 3

  # 执行风格重绘
  img2cton style-repaint -i portrait.jpg -s 3
  img2cton style-repaint --image photo.png --style 5

  # 重绘并保存到指定目录
  img2cton style-repaint -i portrait.jpg -s 3 --output ./downloads
  img2cton style-repaint -i photo.png -s 2 --output ./my_images`,
	RunE: runStyleRepaint,
}

func init() {
	rootCmd.AddCommand(repaintCmd)

	// 人像风格重绘命令标志
	repaintCmd.Flags().StringVarP(&repaintImagePath, "image", "i", "", "图片文件路径")
	repaintCmd.Flags().IntVarP(&styleIndex, "style", "s", 3, "风格索引 (默认: 3)")
	repaintCmd.Flags().BoolVar(&listStyles, "list-styles", false, "显示所有可用的风格类型")
	repaintCmd.Flags().IntVar(&showStyleInfo, "style-info", -999, "显示特定风格的详细信息")
	repaintCmd.Flags().StringVar(&outputDir, "output", "./output", "图片下载目录 (默认: ./output)")
}

// 执行人像风格重绘
func runStyleRepaint(cmd *cobra.Command, args []string) error {
	// 检查是否只是查看风格信息
	if listStyles {
		return showAllStyles()
	}
	
	if showStyleInfo != -999 {
		return showSpecificStyle(showStyleInfo)
	}
	
	// 验证必需参数
	if repaintImagePath == "" {
		return fmt.Errorf("执行风格重绘时必须提供图片路径，使用 -i 参数")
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
	styleRepaintSvc, _, _, _, cosSvc, err := createServices()
	if err != nil {
		return err
	}
	
	// 上传图片
	imageURL, err := uploadImage(cosSvc, repaintImagePath)
	if err != nil {
		return err
	}
	
	// 显示风格信息
	styleType := service.StyleType(styleIndex)
	styleName := styleType.GetStyleName()
	
	// 创建风格重绘任务
	fmt.Printf("\n开始创建人像风格重绘任务...\n")
	fmt.Printf("风格索引: %d (%s)\n", styleIndex, styleName)
	
	createResp, err := styleRepaintSvc.CreateStyleRepaintTask(imageURL, styleIndex)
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
	return pollTaskStatusWithDownload(styleRepaintSvc.GetTaskStatus, taskID, outputDir, true)
}

// 显示所有风格
func showAllStyles() error {
	fmt.Println("🎨 人像风格重绘 - 可用风格列表")
	fmt.Println(strings.Repeat("=", 47))
	
	styles := service.GetAllStyles()
	
	// 表头
	fmt.Printf("%-6s | %-20s | %s\n", "索引", "风格名称", "描述")
	fmt.Println(strings.Repeat("-", 6) + " | " + strings.Repeat("-", 20) + " | " + strings.Repeat("-", 30))
	
	for _, style := range styles {
		index := int(style)
		name := style.GetStyleName()
		description := getStyleDescription(style)
		
		fmt.Printf("%-6d | %-20s | %s\n", index, name, description)
	}
	
	fmt.Println("\n💡 使用提示:")
	fmt.Println("   使用 -s 参数指定风格索引:")
	fmt.Printf("   img2cton style-repaint -i your_photo.jpg -s <风格索引>\n\n")
	fmt.Println("📖 查看特定风格详情:")
	fmt.Printf("   img2cton style-repaint --style-info <风格索引>\n\n")
	
	return nil
}

// 显示特定风格信息
func showSpecificStyle(index int) error {
	styleType := service.StyleType(index)
	styleName := styleType.GetStyleName()
	
	if styleName == "未知风格" {
		return fmt.Errorf("风格索引 %d 不存在", index)
	}
	
	fmt.Printf("🎨 风格详情\n")
	fmt.Printf("风格索引: %d\n", index)
	fmt.Printf("风格名称: %s\n", styleName)
	fmt.Printf("风格描述: %s\n", getStyleDescription(styleType))
	
	// 显示使用示例
	fmt.Printf("\n📝 使用示例:\n")
	fmt.Printf("  img2cton style-repaint -i photo.jpg -s %d\n\n", index)
	
	return nil
}

// 获取风格描述
func getStyleDescription(style service.StyleType) string {
	switch style {
	case service.StyleCustom:
		return "根据上传的参考图像进行风格转换"
	case service.StyleRetroComic:
		return "复古漫画风格，怀旧色调"
	case service.Style3DFairy:
		return "3D童话风格，梦幻立体效果"
	case service.StyleAnime:
		return "二次元动漫风格，日系画风"
	case service.StyleFresh:
		return "小清新风格，清淡自然色调"
	case service.StyleFutureTech:
		return "未来科技风格，赛博朋克感"
	case service.StyleChineseInk:
		return "国画古风，水墨画效果"
	case service.StyleGeneralWar:
		return "将军百战风格，英雄气概"
	case service.StyleColorfulCart:
		return "炫彩卡通风格，色彩鲜艳"
	case service.StyleElegantChin:
		return "清雅国风，古典优雅"
	case service.StyleNewYear:
		return "喜迎新年风格，节日氛围"
	default:
		return "风格描述暂未定义"
	}
}
