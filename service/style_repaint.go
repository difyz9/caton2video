package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// StyleType 风格类型枚举
type StyleType int

const (
	StyleCustom       StyleType = -1 // 参考上传图像风格
	StyleRetroComic   StyleType = 0  // 复古漫画
	Style3DFairy      StyleType = 1  // 3D童话
	StyleAnime        StyleType = 2  // 二次元
	StyleFresh        StyleType = 3  // 小清新
	StyleFutureTech   StyleType = 4  // 未来科技
	StyleChineseInk   StyleType = 5  // 国画古风
	StyleGeneralWar   StyleType = 6  // 将军百战
	StyleColorfulCart StyleType = 7  // 炫彩卡通
	StyleElegantChin  StyleType = 8  // 清雅国风
	StyleNewYear      StyleType = 9  // 喜迎新年
)

// GetStyleName 获取风格名称
func (st StyleType) GetStyleName() string {
	switch st {
	case StyleCustom:
		return "参考上传图像风格"
	case StyleRetroComic:
		return "复古漫画"
	case Style3DFairy:
		return "3D童话"
	case StyleAnime:
		return "二次元"
	case StyleFresh:
		return "小清新"
	case StyleFutureTech:
		return "未来科技"
	case StyleChineseInk:
		return "国画古风"
	case StyleGeneralWar:
		return "将军百战"
	case StyleColorfulCart:
		return "炫彩卡通"
	case StyleElegantChin:
		return "清雅国风"
	case StyleNewYear:
		return "喜迎新年"
	default:
		return "未知风格"
	}
}

// GetAllStyles 获取所有可用的风格类型
func GetAllStyles() []StyleType {
	return []StyleType{
		StyleCustom,
		StyleRetroComic,
		Style3DFairy,
		StyleAnime,
		StyleFresh,
		StyleFutureTech,
		StyleChineseInk,
		StyleGeneralWar,
		StyleColorfulCart,
		StyleElegantChin,
		StyleNewYear,
	}
}

// StyleRepaintRequest 人像风格重绘请求结构
type StyleRepaintRequest struct {
	Model string `json:"model"`
	Input struct {
		ImageURL   string `json:"image_url"`
		StyleIndex int    `json:"style_index"`
	} `json:"input"`
}

// CreateTaskResponse 创建任务响应结构
type CreateTaskResponse struct {
	Output struct {
		TaskID string `json:"task_id"`
	} `json:"output"`
	RequestID string `json:"request_id"`
}

// TaskStatusResponse 任务状态查询响应结构
type TaskStatusResponse struct {
	Output struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
		Results    []struct {
			URL string `json:"url"`
		} `json:"results,omitempty"`
	} `json:"output"`
	RequestID string `json:"request_id"`
}

// StyleRepaintService 人像风格重绘服务
type StyleRepaintService struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewStyleRepaintService 创建新的人像风格重绘服务实例
func NewStyleRepaintService(apiKey string) *StyleRepaintService {
	return &StyleRepaintService{
		apiKey:  apiKey,
		baseURL: "https://dashscope.aliyuncs.com/api/v1",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateStyleRepaintTask 创建人像风格重绘任务
func (s *StyleRepaintService) CreateStyleRepaintTask(imageURL string, styleIndex int) (*CreateTaskResponse, error) {
	// 构建请求数据
	request := StyleRepaintRequest{
		Model: "wanx-style-repaint-v1",
	}
	request.Input.ImageURL = imageURL
	request.Input.StyleIndex = styleIndex

	// 序列化请求数据
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("序列化请求数据失败: %v", err)
	}

	// 创建HTTP请求
	url := s.baseURL + "/services/aigc/image-generation/generation"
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

// GetTaskStatus 根据任务ID查询任务状态
func (s *StyleRepaintService) GetTaskStatus(taskID string) (*TaskStatusResponse, error) {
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
