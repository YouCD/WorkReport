package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"WorkReport/internal/config"
	"WorkReport/pkg/types"

	"github.com/sashabaranov/go-openai"
	"github.com/youcd/toolkit/log"
)

func WorkTypes(ctx context.Context, content, workTypes string) (*types.LlmType, error) {
	conf := openai.DefaultAnthropicConfig(config.Cfg.LLM.ApiKey, config.Cfg.LLM.BaseURL)
	conf.APIType = openai.APITypeOpenAI
	client := openai.NewClientWithConfig(conf)
	resp, err := client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: config.Cfg.LLM.Model,
			Messages: []openai.ChatCompletionMessage{
				{Role: "system", Content: fmt.Sprintf(promptA, workTypes)},
				{Role: "user", Content: content},
			},
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)
	if err != nil {
		log.WithCtx(context.Background()).Error("解码响应时发生错误:", err)
		return nil, fmt.Errorf("创建对话请求失败: %w", err)
	}

	Content := resp.Choices[0].Message.Content

	var t types.LlmType

	err = json.Unmarshal([]byte(stripJSONFence(Content)), &t)
	if err != nil {
		return nil, fmt.Errorf("解析LLM响应失败: %w", err)
	}

	return &t, nil
}

func WeekWorkLog(ctx context.Context, contents string) (*types.LlmContents, error) {
	conf := openai.DefaultAnthropicConfig(config.Cfg.LLM.ApiKey, config.Cfg.LLM.BaseURL)
	conf.APIType = openai.APITypeOpenAI
	client := openai.NewClientWithConfig(conf)
	resp, err := client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: config.Cfg.LLM.Model,
			Messages: []openai.ChatCompletionMessage{
				{Role: "system", Content: config.Cfg.LLM.Prompt},
				{Role: "user", Content: "工作内容: " + contents},
			},
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)
	if err != nil {
		log.WithCtx(context.Background()).Error("解码响应时发生错误:", err)
		return nil, fmt.Errorf("创建对话请求失败: %w", err)
	}

	Content := resp.Choices[0].Message.Content
	var t types.LlmContents
	err = json.Unmarshal([]byte(stripJSONFence(Content)), &t)
	if err != nil {
		log.WithCtx(context.Background()).Debug(Content)
		return nil, fmt.Errorf("解析LLM响应失败: %w", err)
	}
	log.WithCtx(context.Background()).Debug(Content)
	return &t, nil
}

func stripJSONFence(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
