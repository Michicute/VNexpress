package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OpenAIClient struct {
	apiKey string
	model  string
	client *http.Client
}

func NewOpenAIClient(apiKey string, model string) *OpenAIClient {
	return &OpenAIClient{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type ChatCompletionMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

type toolChatCompletionRequest struct {
	Model      string                  `json:"model"`
	Messages   []ChatCompletionMessage `json:"messages"`
	Tools      []Tool                  `json:"tools,omitempty"`
	ToolChoice string                  `json:"tool_choice,omitempty"`
}

type toolChatCompletionResponse struct {
	Choices []struct {
		Message ChatCompletionMessage `json:"message"`
	} `json:"choices"`
}

func (c *OpenAIClient) Chat(ctx context.Context, messages []ChatMessage) (string, error) {
	if c.apiKey == "" {
		return "", errors.New("OPENAI_API_KEY is required")
	}

	requestBody := chatCompletionRequest{
		Model:    c.model,
		Messages: messages,
	}

	rawBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.openai.com/v1/chat/completions",
		bytes.NewReader(rawBody),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	response, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("openai request failed: status=%d body=%s", response.StatusCode, string(body))
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}

	if len(parsed.Choices) == 0 {
		return "", errors.New("openai returned no choices")
	}

	return parsed.Choices[0].Message.Content, nil
}

func (c *OpenAIClient) ChatWithTools(ctx context.Context, messages []ChatCompletionMessage, tools []Tool) (ChatCompletionMessage, error) {
	if c.apiKey == "" {
		return ChatCompletionMessage{}, errors.New("OPENAI_API_KEY is required")
	}

	requestBody := toolChatCompletionRequest{
		Model:    c.model,
		Messages: messages,
	}
	if len(tools) > 0 {
		requestBody.Tools = tools
		requestBody.ToolChoice = "auto"
	}

	rawBody, err := json.Marshal(requestBody)
	if err != nil {
		return ChatCompletionMessage{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.openai.com/v1/chat/completions",
		bytes.NewReader(rawBody),
	)
	if err != nil {
		return ChatCompletionMessage{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	response, err := c.client.Do(req)
	if err != nil {
		return ChatCompletionMessage{}, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return ChatCompletionMessage{}, err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ChatCompletionMessage{}, fmt.Errorf("openai request failed: status=%d body=%s", response.StatusCode, string(body))
	}

	var parsed toolChatCompletionResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ChatCompletionMessage{}, err
	}

	if len(parsed.Choices) == 0 {
		return ChatCompletionMessage{}, errors.New("openai returned no choices")
	}

	return parsed.Choices[0].Message, nil
}
