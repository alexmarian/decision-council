package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenRouterClient struct {
	apiKey string
	client *http.Client
	model  string
}

type OpenRouterRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenRouterResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewOpenRouterClient(apiKey string) *OpenRouterClient {
	return &OpenRouterClient{
		apiKey: apiKey,
		model:  "mistralai/mistral-7b",
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func NewOpenRouterClientWithModel(apiKey, model string) *OpenRouterClient {
	return &OpenRouterClient{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (c *OpenRouterClient) Generate(model, prompt, systemPrompt string) (string, error) {
	messages := []ChatMessage{}

	if systemPrompt != "" {
		messages = append(messages, ChatMessage{
			Role:    "system",
			Content: systemPrompt,
		})
	}

	messages = append(messages, ChatMessage{
		Role:    "user",
		Content: prompt,
	})

	reqBody := OpenRouterRequest{
		Model:    model,
		Messages: messages,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	req.Header.Set("HTTP-Referer", "https://github.com/anthropics/claude-code")
	req.Header.Set("X-Title", "Decision Council")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call OpenRouter API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var orResp OpenRouterResponse
	if err := json.Unmarshal(respBody, &orResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w (response: %s)", err, string(respBody))
	}

	if orResp.Error != nil {
		return "", fmt.Errorf("openrouter error: %s - %s", orResp.Error.Code, orResp.Error.Message)
	}

	if len(orResp.Choices) == 0 {
		return "", fmt.Errorf("no response choices returned from OpenRouter")
	}

	return orResp.Choices[0].Message.Content, nil
}

func (c *OpenRouterClient) IsAvailable() bool {
	if c.apiKey == "" {
		return false
	}

	// Use mistralai/mistral-7b as a known-to-exist model for availability check
	reqBody := OpenRouterRequest{
		Model: "mistralai/mistral-7b",
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: "ping",
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return false
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return false
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	req.Header.Set("HTTP-Referer", "https://github.com/anthropics/claude-code")
	req.Header.Set("X-Title", "Decision Council")

	resp, err := c.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// Accept 200, 201, or even 429 (rate limit) as signs the API is available
	// Only fail on connection errors or auth errors
	return resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden
}

func (c *OpenRouterClient) CheckConnection() (bool, string) {
	if c.apiKey == "" {
		return false, "API key is not set"
	}

	// Use mistralai/mistral-7b as a known-to-exist model for availability check
	checkModel := "mistralai/mistral-7b"
	reqBody := OpenRouterRequest{
		Model: checkModel,
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: "ping",
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return false, fmt.Sprintf("Failed to prepare request: %v", err)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return false, fmt.Sprintf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	req.Header.Set("HTTP-Referer", "https://github.com/anthropics/claude-code")
	req.Header.Set("X-Title", "Decision Council")

	resp, err := c.client.Do(req)
	if err != nil {
		return false, fmt.Sprintf("Connection failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return true, "Connection successful"
	case http.StatusUnauthorized:
		return false, "Invalid API key (401 Unauthorized) - Check your OPEN_ROUTER_KEY"
	case http.StatusForbidden:
		return false, "Access forbidden (403) - Check your account status and credits"
	case http.StatusTooManyRequests:
		return true, "Rate limited but API is available - try again shortly"
	case http.StatusBadRequest:
		// Try to parse error message
		var errResp struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.Unmarshal(respBody, &errResp)
		if strings.Contains(errResp.Error.Message, "not a valid model") {
			return true, fmt.Sprintf("OpenRouter is available but your configured model might not exist. Trying with: %s", c.model)
		}
		return false, fmt.Sprintf("Bad request (400): %s", string(respBody))
	default:
		return resp.StatusCode < 400, fmt.Sprintf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}
}
