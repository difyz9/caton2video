package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Text2ImageService 阿里云文生图服务
type Text2ImageService struct {
	APIKey  string
	BaseURL string
}

// Text2ImageCreateTaskRequest 创建文本转图片任务请求
type Text2ImageCreateTaskRequest struct {
	Model      string                 `json:"model"`
	Input      Text2ImageInput        `json:"input"`
	Parameters Text2ImageParameters   `json:"parameters"`
}

type Text2ImageInput struct {
	Prompt string `json:"prompt"`
}

type Text2ImageParameters struct {
	Size string `json:"size"`
	N    int    `json:"n"`
}

// Text2ImageQueryTaskResponse 查询文本转图片任务响应
type Text2ImageQueryTaskResponse struct {
	Output struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
		Results    []struct {
			URL string `json:"url"`
		} `json:"results"`
	} `json:"output"`
	RequestID string `json:"request_id"`
}

// NewText2ImageService 创建新的文生图服务
func NewText2ImageService(apiKey string) *Text2ImageService {
	return &Text2ImageService{
		APIKey:  apiKey,
		BaseURL: "https://dashscope.aliyuncs.com/api/v1",
	}
}

// CreateTask 创建文生图任务
func (s *Text2ImageService) CreateTask(prompt, size string, n int) (*CreateTaskResponse, error) {
	request := Text2ImageCreateTaskRequest{
		Model: "wanx2.1-t2i-turbo",
		Input: Text2ImageInput{
			Prompt: prompt,
		},
		Parameters: Text2ImageParameters{
			Size: size,
			N:    n,
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	url := s.BaseURL + "/services/aigc/text2image/image-synthesis"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("X-DashScope-Async", "enable")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var response CreateTaskResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	return &response, nil
}

// QueryTask 根据task_id查询任务结果
func (s *Text2ImageService) QueryTask(taskID string) (*Text2ImageQueryTaskResponse, error) {
	url := s.BaseURL + "/tasks/" + taskID
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var response Text2ImageQueryTaskResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	return &response, nil
}

// WaitForTaskCompletion 等待任务完成
func (s *Text2ImageService) WaitForTaskCompletion(taskID string, maxWaitTime time.Duration) (*Text2ImageQueryTaskResponse, error) {
	timeout := time.After(maxWaitTime)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("task completion timeout after %v", maxWaitTime)
		case <-ticker.C:
			response, err := s.QueryTask(taskID)
			if err != nil {
				fmt.Printf("Query task error: %v, retrying...\n", err)
				continue
			}

			fmt.Printf("Task status: %s\n", response.Output.TaskStatus)

			switch response.Output.TaskStatus {
			case "SUCCEEDED":
				return response, nil
			case "FAILED":
				return nil, fmt.Errorf("task failed")
			case "PENDING", "RUNNING":
				// 继续等待
				continue
			default:
				return nil, fmt.Errorf("unknown task status: %s", response.Output.TaskStatus)
			}
		}
	}
}

// GenerateImages 生成图像的完整流程
func (s *Text2ImageService) GenerateImages(prompt, size string, n int) (*Text2ImageQueryTaskResponse, error) {
	// 1. 创建任务
	fmt.Printf("Creating task with prompt: %s\n", prompt)
	createResp, err := s.CreateTask(prompt, size, n)
	if err != nil {
		return nil, fmt.Errorf("create task failed: %w", err)
	}

	taskID := createResp.Output.TaskID
	fmt.Printf("Task created with ID: %s\n", taskID)

	// 2. 等待任务完成
	fmt.Println("Waiting for task completion...")
	queryResp, err := s.WaitForTaskCompletion(taskID, 5*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("wait for task completion failed: %w", err)
	}

	return queryResp, nil
}
