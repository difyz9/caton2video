package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ImageEditRequest 图像编辑请求结构
type ImageEditRequest struct {
	Model  string `json:"model"`
	Input  struct {
		Function     string `json:"function"`
		Prompt       string `json:"prompt"`
		BaseImageURL string `json:"base_image_url"`
	} `json:"input"`
	Parameters struct {
		N int `json:"n"`
	} `json:"parameters"`
}

// ImageEditService 图像编辑服务
type ImageEditService struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewImageEditService 创建新的图像编辑服务实例
func NewImageEditService(apiKey string) *ImageEditService {
	return &ImageEditService{
		apiKey:  apiKey,
		baseURL: "https://dashscope.aliyuncs.com/api/v1",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateImageEditTask 创建图像编辑任务
func (s *ImageEditService) CreateImageEditTask(function, prompt, baseImageURL string, n int) (*CreateTaskResponse, error) {
	// 构建请求数据
	request := ImageEditRequest{
		Model: "wanx2.1-imageedit",
	}
	request.Input.Function = function
	request.Input.Prompt = prompt
	request.Input.BaseImageURL = baseImageURL
	request.Parameters.N = n

	// 序列化请求数据
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("序列化请求数据失败: %v", err)
	}

	// 创建HTTP请求
	url := s.baseURL + "/services/aigc/image2image/image-synthesis"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("X-DashScope-Async", "enable")

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var response CreateTaskResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return &response, nil
}

// GetTaskStatus 根据任务ID查询任务状态（复用已有的方法）
func (s *ImageEditService) GetTaskStatus(taskID string) (*TaskStatusResponse, error) {
	// 创建HTTP请求
	url := fmt.Sprintf("%s/tasks/%s", s.baseURL, taskID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var response TaskStatusResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return &response, nil
}
