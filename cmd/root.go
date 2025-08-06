/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"log"

	"github.com/spf13/cobra"
)

var (
	// 全局配置
	configFile string
	verbose    bool
	
	// 版本信息
	version   = "1.0.0"
	gitCommit = "unknown"
	buildDate = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "img2cton",
	Version: version,
	Short:   "图像风格重绘和编辑工具",
	Long: `img2cton是一个强大的图像处理工具，支持:
- 人像风格重绘
- 图像风格编辑 
- 文本转图片生成
- 图片转视频生成
- 首尾帧生成视频（关键帧插值）
- 视频帧提取（提取最后一帧图片）
- 链式视频生成（多提示词连续视频）
- 风格类型查询
- 自动上传图片到腾讯云COS
- 异步任务处理和状态查询`,
	Example: `  # 查看可用风格
  img2cton style-repaint --list-styles

  # 查看特定风格详情
  img2cton style-repaint --style-info 3

  # 人像风格重绘
  img2cton style-repaint -i photo.jpg -s 3

  # 图像编辑
  img2cton image-edit -i house.jpg -p "把房子变成木板风格" -n 2

  # 文本转图片
  img2cton text2image -p "一只可爱的小猫" -s "1024*1024" -n 2

  # 图片转视频
  img2cton img2video -i photo.jpg -p "让图片中的人物动起来" -r "1080P"

  # 提取视频最后一帧
  img2cton extract-frame -i video.mp4

  # 链式视频生成
  img2cton video-chain -i start.jpg -p "动作1,动作2,动作3"`,
}


// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func init() {
	// 全局标志
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "配置文件路径 (默认从当前目录加载.env)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "显示详细输出")
}



// ./img2cton extract-frame -i output/video_20250806_122852.mp4 --position last


//  ./img2cton img2video -i output/frame_last_20250806_125020.jpg -p "美女侠女持剑与黑衣刺客在竹林对峙，剑尖直指对方咽喉，竹叶被剑气震得簌簌飘落，特写她握剑的手青筋微露，嘴角带一丝冷笑，画面明暗对比强烈"