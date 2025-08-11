package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"ai-in-app/pkg/deepseek"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// ChatRequest HTTP聊天请求
type ChatRequest struct {
	Message     string             `json:"message"`
	Model       string             `json:"model"`
	Temperature float64            `json:"temperature"`
	MaxTokens   int                `json:"max_tokens"`
	History     []deepseek.Message `json:"history"`
}

// ChatResponse HTTP聊天响应
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choice  struct {
		Index   int              `json:"index"`
		Message deepseek.Message `json:"message"`
	} `json:"choice"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// Chat 处理聊天请求
func Chat(ctx context.Context, c *app.RequestContext) {
	var req ChatRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	// 设置默认值
	if req.Model == "" {
		req.Model = "deepseek-chat"
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 1000
	}

	// 构建消息历史
	messages := make([]deepseek.Message, 0)
	if len(req.History) > 0 {
		messages = append(messages, req.History...)
	}
	messages = append(messages, deepseek.Message{
		Role:    "user",
		Content: req.Message,
	})

	// 创建DeepSeek客户端
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": "DEEPSEEK_API_KEY not configured",
		})
		return
	}

	baseURL := os.Getenv("DEEPSEEK_BASE_URL")
	client := deepseek.NewClient(apiKey, baseURL)

	// 发送请求
	deepseekReq := &deepseek.ChatRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	resp, err := client.Chat(deepseekReq)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("DeepSeek API error: %v", err),
		})
		return
	}

	// 转换响应格式
	httpResp := ChatResponse{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Choice: struct {
			Index   int              `json:"index"`
			Message deepseek.Message `json:"message"`
		}{
			Index:   resp.Choices[0].Index,
			Message: resp.Choices[0].Message,
		},
		Usage: struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		}{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}

	c.JSON(consts.StatusOK, httpResp)
}

// StreamChat 处理流式聊天请求
func StreamChat(ctx context.Context, c *app.RequestContext) {
	var req ChatRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	// 设置默认值
	if req.Model == "" {
		req.Model = "deepseek-chat"
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 1000
	}

	// 构建消息历史
	messages := make([]deepseek.Message, 0)
	if len(req.History) > 0 {
		messages = append(messages, req.History...)
	}
	messages = append(messages, deepseek.Message{
		Role:    "user",
		Content: req.Message,
	})

	// 创建DeepSeek客户端
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": "DEEPSEEK_API_KEY not configured",
		})
		return
	}

	baseURL := os.Getenv("DEEPSEEK_BASE_URL")
	client := deepseek.NewClient(apiKey, baseURL)

	// 发送流式请求
	deepseekReq := &deepseek.ChatRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	stream, err := client.StreamChat(deepseekReq)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("DeepSeek API error: %v", err),
		})
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 发送流式数据
	for resp := range stream {
		if len(resp.Choices) > 0 {
			choice := resp.Choices[0]
			streamResp := map[string]interface{}{
				"id":      resp.ID,
				"object":  resp.Object,
				"created": resp.Created,
				"model":   resp.Model,
				"choice": map[string]interface{}{
					"index": choice.Index,
					"delta": choice.Delta,
				},
			}

			data, _ := json.Marshal(streamResp)
			c.WriteString("data: " + string(data) + "\n\n")
			c.Flush()
		}
	}

	c.WriteString("data: [DONE]\n\n")
	c.Flush()
}
