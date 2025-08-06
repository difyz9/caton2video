package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Image2VideoService 阿里云图生视频服务
type Image2VideoService struct {
	APIKey  string
	BaseURL string
}

// Image2VideoRequest 图生视频任务请求
type Image2VideoRequest struct {
	Model      string                `json:"model"`
	Input      Image2VideoInput      `json:"input"`
	Parameters Image2VideoParameters `json:"parameters"`
}

type Image2VideoInput struct {
	Prompt         string `json:"prompt"`
	ImgURL         string `json:"img_url,omitempty"`          // 单帧图片URL
	FirstFrameURL  string `json:"first_frame_url,omitempty"`  // 首帧图片URL
	LastFrameURL   string `json:"last_frame_url,omitempty"`   // 尾帧图片URL
}

type Image2VideoParameters struct {
	Resolution   string `json:"resolution"`
	PromptExtend bool   `json:"prompt_extend"`
}

// Image2VideoResponse 图生视频任务响应
type Image2VideoResponse struct {
	Output struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
	} `json:"output"`
	RequestID string `json:"request_id"`
}

// QueryVideoTaskResponse 查询视频任务响应
type QueryVideoTaskResponse struct {
	Output struct {
		TaskID        string `json:"task_id"`
		TaskStatus    string `json:"task_status"`
		SubmitTime    string `json:"submit_time"`
		ScheduledTime string `json:"scheduled_time"`
		EndTime       string `json:"end_time"`
		VideoURL      string `json:"video_url"`
		OrigPrompt    string `json:"orig_prompt"`
		ActualPrompt  string `json:"actual_prompt"`
		Code          string `json:"code,omitempty"`
		Message       string `json:"message,omitempty"`
	} `json:"output"`
	Usage struct {
		Duration   int `json:"duration"`
		VideoCount int `json:"video_count"`
		SR         int `json:"SR"`
	} `json:"usage"`
	RequestID string `json:"request_id"`
	Code      string `json:"code,omitempty"`
	Message   string `json:"message,omitempty"`
}

// NewImage2VideoService 创建新的图生视频服务
func NewImage2VideoService(apiKey string) *Image2VideoService {
	return &Image2VideoService{
		APIKey:  apiKey,
		BaseURL: "https://dashscope.aliyuncs.com/api/v1",
	}
}

// CreateTask 创建图生视频任务
func (s *Image2VideoService) CreateTask(prompt, imgURL, resolution string, promptExtend bool) (*Image2VideoResponse, error) {
	request := Image2VideoRequest{
		Model: "wan2.2-i2v-plus",
		Input: Image2VideoInput{
			Prompt: prompt,
			ImgURL: imgURL,
		},
		Parameters: Image2VideoParameters{
			Resolution:   resolution,
			PromptExtend: promptExtend,
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	url := s.BaseURL + "/services/aigc/video-generation/video-synthesis"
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

	var response Image2VideoResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	return &response, nil
}

// CreateTaskWithFrames 创建首尾帧生视频任务
func (s *Image2VideoService) CreateTaskWithFrames(prompt, firstFrameURL, lastFrameURL, resolution string, promptExtend bool) (*Image2VideoResponse, error) {
	request := Image2VideoRequest{
		Model: "wanx2.1-kf2v-plus", // 使用支持首尾帧的模型
		Input: Image2VideoInput{
			Prompt:        prompt,
			FirstFrameURL: firstFrameURL,
			LastFrameURL:  lastFrameURL,
		},
		Parameters: Image2VideoParameters{
			Resolution:   resolution,
			PromptExtend: promptExtend,
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	url := s.BaseURL + "/services/aigc/image2video/video-synthesis"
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

	var response Image2VideoResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	return &response, nil
}

// QueryTask 查询视频任务结果
func (s *Image2VideoService) QueryTask(taskID string) (*QueryVideoTaskResponse, error) {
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

	var response QueryVideoTaskResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	return &response, nil
}

// WaitForTaskCompletion 等待视频任务完成
func (s *Image2VideoService) WaitForTaskCompletion(taskID string, maxWaitTime time.Duration) (*QueryVideoTaskResponse, error) {
	timeout := time.After(maxWaitTime)
	ticker := time.NewTicker(10 * time.Second) // 视频生成较慢，间隔稍长
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("video task completion timeout after %v", maxWaitTime)
		case <-ticker.C:
			response, err := s.QueryTask(taskID)
			if err != nil {
				fmt.Printf("Query video task error: %v, retrying...\n", err)
				continue
			}

			fmt.Printf("Video task status: %s\n", response.Output.TaskStatus)

			switch response.Output.TaskStatus {
			case "SUCCEEDED":
				return response, nil
			case "FAILED":
				var errorMsg string
				if response.Output.Message != "" {
					errorMsg = fmt.Sprintf("任务失败: %s", response.Output.Message)
				} else if response.Message != "" {
					errorMsg = fmt.Sprintf("任务失败: %s", response.Message)
				} else {
					errorMsg = "视频生成任务失败，原因未知"
				}
				
				if response.Output.Code != "" {
					errorMsg += fmt.Sprintf(" (错误码: %s)", response.Output.Code)
				} else if response.Code != "" {
					errorMsg += fmt.Sprintf(" (错误码: %s)", response.Code)
				}
				
				return nil, fmt.Errorf("%s", errorMsg)
			case "PENDING", "RUNNING":
				// 继续等待
				continue
			default:
				return nil, fmt.Errorf("未知的视频任务状态: %s", response.Output.TaskStatus)
			}
		}
	}
}

// waitForTaskCompletion 等待视频任务完成并返回视频URL
func (s *Image2VideoService) waitForTaskCompletion(taskID string) (string, error) {
	url := fmt.Sprintf("%s/services/aigc/video-generation/video-synthesis/%s", s.BaseURL, taskID)
	client := &http.Client{Timeout: 30 * time.Second}

	for {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return "", fmt.Errorf("创建查询请求失败: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+s.APIKey)

		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("发送查询请求失败: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("读取响应失败: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("查询任务失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
		}

		var queryResponse QueryVideoTaskResponse
		if err := json.Unmarshal(body, &queryResponse); err != nil {
			return "", fmt.Errorf("解析响应失败: %v", err)
		}

		if queryResponse.Output.TaskStatus == "SUCCEEDED" {
			return queryResponse.Output.VideoURL, nil
		} else if queryResponse.Output.TaskStatus == "FAILED" {
			return "", fmt.Errorf("任务失败: %s", queryResponse.Output.Message)
		}

		fmt.Printf("任务状态: %s, 等待中...\n", queryResponse.Output.TaskStatus)
		time.Sleep(5 * time.Second)
	}
}

// GenerateVideo 生成视频的完整流程
func (s *Image2VideoService) GenerateVideo(prompt, imgURL, resolution string, promptExtend bool) (*QueryVideoTaskResponse, error) {
	// 1. 创建图生视频任务
	fmt.Printf("Creating video task with prompt: %s\n", prompt)
	fmt.Printf("Using image URL: %s\n", imgURL)
	createResp, err := s.CreateTask(prompt, imgURL, resolution, promptExtend)
	if err != nil {
		return nil, fmt.Errorf("create video task failed: %w", err)
	}

	taskID := createResp.Output.TaskID
	fmt.Printf("Video task created with ID: %s\n", taskID)

	// 2. 等待任务完成（视频生成通常需要更长时间）
	fmt.Println("Waiting for video task completion...")
	queryResp, err := s.WaitForTaskCompletion(taskID, 10*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("wait for video task completion failed: %w", err)
	}

	return queryResp, nil
}

// GenerateVideoWithFrames 基于首尾帧生成视频的完整流程
func (s *Image2VideoService) GenerateVideoWithFrames(prompt, firstFrameURL, lastFrameURL, resolution string, promptExtend bool) (*QueryVideoTaskResponse, error) {
	// 1. 创建首尾帧生视频任务
	fmt.Printf("Creating key-frame video task with prompt: %s\n", prompt)
	fmt.Printf("First frame URL: %s\n", firstFrameURL)
	fmt.Printf("Last frame URL: %s\n", lastFrameURL)
	createResp, err := s.CreateTaskWithFrames(prompt, firstFrameURL, lastFrameURL, resolution, promptExtend)
	if err != nil {
		return nil, fmt.Errorf("create key-frame video task failed: %w", err)
	}

	taskID := createResp.Output.TaskID
	fmt.Printf("Key-frame video task created with ID: %s\n", taskID)

	// 2. 等待任务完成（视频生成通常需要更长时间）
	fmt.Println("Waiting for key-frame video task completion...")
	queryResp, err := s.WaitForTaskCompletion(taskID, 10*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("wait for key-frame video task completion failed: %w", err)
	}

	return queryResp, nil
}
