package service

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// COSConfig COS配置
type COSConfig struct {
	SecretID  string
	SecretKey string
	Region    string
	Bucket    string
	Domain    string // 可选，自定义域名
}

// COSService COS上传服务
type COSService struct {
	client *cos.Client
	config *COSConfig
}

// NewCOSService 创建新的COS服务实例
func NewCOSService(config *COSConfig) (*COSService, error) {
	if config.SecretID == "" || config.SecretKey == "" || config.Region == "" || config.Bucket == "" {
		return nil, fmt.Errorf("COS配置不完整：SecretID、SecretKey、Region、Bucket不能为空")
	}

	// 构建COS URL
	bucketURL := fmt.Sprintf("https://%s.cos.%s.myqcloud.com", config.Bucket, config.Region)
	u, err := url.Parse(bucketURL)
	if err != nil {
		return nil, fmt.Errorf("解析COS URL失败: %v", err)
	}

	// 创建COS客户端
	b := &cos.BaseURL{BucketURL: u}
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.SecretID,
			SecretKey: config.SecretKey,
		},
	})

	return &COSService{
		client: client,
		config: config,
	}, nil
}

// UploadImage 上传图片到COS
func (s *COSService) UploadImage(localPath string) (string, error) {
	// 检查文件是否存在
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", localPath)
	}

	// 生成对象键名（使用时间戳避免重名）
	filename := filepath.Base(localPath)
	ext := filepath.Ext(filename)
	nameWithoutExt := strings.TrimSuffix(filename, ext)
	objectKey := fmt.Sprintf("images/%s_%d%s", nameWithoutExt, time.Now().Unix(), ext)

	// 打开本地文件
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	// 上传文件
	ctx := context.Background()
	_, err = s.client.Object.Put(ctx, objectKey, file, nil)
	if err != nil {
		return "", fmt.Errorf("上传文件到COS失败: %v", err)
	}

	// 生成访问URL
	var imageURL string
	if s.config.Domain != "" {
		// 使用自定义域名
		imageURL = fmt.Sprintf("https://%s/%s", s.config.Domain, objectKey)
	} else {
		// 使用默认COS域名
		imageURL = fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", 
			s.config.Bucket, s.config.Region, objectKey)
	}

	return imageURL, nil
}

// DeleteImage 删除COS上的图片
func (s *COSService) DeleteImage(objectKey string) error {
	ctx := context.Background()
	_, err := s.client.Object.Delete(ctx, objectKey)
	if err != nil {
		return fmt.Errorf("删除COS文件失败: %v", err)
	}
	return nil
}

// GetImageURL 根据对象键获取图片URL
func (s *COSService) GetImageURL(objectKey string) string {
	if s.config.Domain != "" {
		return fmt.Sprintf("https://%s/%s", s.config.Domain, objectKey)
	}
	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", 
		s.config.Bucket, s.config.Region, objectKey)
}

// LoadCOSConfigFromEnv 从环境变量加载COS配置
func LoadCOSConfigFromEnv() *COSConfig {
	return &COSConfig{
		SecretID:  os.Getenv("TENCENT_SECRET_ID"),
		SecretKey: os.Getenv("TENCENT_SECRET_KEY"),
		Region:    os.Getenv("COS_REGION"),
		Bucket:    os.Getenv("COS_BUCKET"),
		Domain:    os.Getenv("COS_DOMAIN"), // 可选
	}
}
