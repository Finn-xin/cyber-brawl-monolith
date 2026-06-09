package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/config"
)

// NewChatModelForNode creates an independent ChatModel instance for a specific graph node.
// Uses a direct HTTP client that calls the Anthropic Messages API format (/v1/messages).
func NewChatModelForNode(ctx context.Context, cfg *config.NodeModelConfig) (model.ChatModel, error) {
	return &TalChatModel{
		baseURL:     strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:      cfg.APIKey,
		model:       cfg.Model,
		maxTokens:   cfg.MaxTokens,
		temperature: cfg.Temperature,
		httpClient:  &http.Client{Timeout: 120 * time.Second},
	}, nil
}

// TalChatModel implements eino's model.ChatModel interface using the Anthropic Messages API format.
type TalChatModel struct {
	baseURL     string
	apiKey      string
	model       string
	maxTokens   int
	temperature float32
	httpClient  *http.Client
}

// talRequest is the request body for /v1/messages.
type talRequest struct {
	Model       string       `json:"model"`
	MaxTokens   int          `json:"max_tokens"`
	Temperature float32      `json:"temperature,omitempty"`
	System      string       `json:"system,omitempty"`
	Messages    []talMessage `json:"messages"`
}

type talMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"` // string or []talContentBlock
}

type talContentBlock struct {
	Type   string          `json:"type"`
	Text   string          `json:"text,omitempty"`
	Source *talImageSource `json:"source,omitempty"`
}

type talImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type,omitempty"`
	Data      string `json:"data,omitempty"`
	URL       string `json:"url,omitempty"`
}

// talResponse is the response from /v1/messages.
type talResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (m *TalChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	req := m.buildRequest(messages)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	endpoint := m.baseURL + "/messages"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+m.apiKey)

	resp, err := m.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var talResp talResponse
	if err := json.Unmarshal(respBody, &talResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w (body: %s)", err, string(respBody))
	}

	// Extract text content from response
	var content strings.Builder
	for _, block := range talResp.Content {
		if block.Type == "text" {
			content.WriteString(block.Text)
		}
	}

	return &schema.Message{
		Role:    schema.Assistant,
		Content: content.String(),
	}, nil
}

func (m *TalChatModel) Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	// For MVP, stream is not needed. Fall back to Generate and wrap in a single-message stream.
	msg, err := m.Generate(ctx, messages, opts...)
	if err != nil {
		return nil, err
	}
	r, w := schema.Pipe[*schema.Message](1)
	go func() {
		defer w.Close()
		w.Send(msg, nil)
	}()
	return r, nil
}

func (m *TalChatModel) BindTools(tools []*schema.ToolInfo) error {
	return nil
}

func (m *TalChatModel) buildRequest(messages []*schema.Message) *talRequest {
	req := &talRequest{
		Model:       m.model,
		MaxTokens:   m.maxTokens,
		Temperature: m.temperature,
	}

	var talMessages []talMessage
	for _, msg := range messages {
		switch msg.Role {
		case schema.System:
			req.System = msg.Content
		case schema.User:
			if len(msg.MultiContent) > 0 {
				// Multimodal message: build content blocks
				var blocks []talContentBlock
				for _, part := range msg.MultiContent {
					switch part.Type {
					case schema.ChatMessagePartTypeText:
						blocks = append(blocks, talContentBlock{
							Type: "text",
							Text: part.Text,
						})
					case schema.ChatMessagePartTypeImageURL:
						if part.ImageURL != nil {
							url := part.ImageURL.URL
							// Extract base64 data from data URL
							// Format: data:image/jpeg;base64,/9j/4AA...
							parts := strings.SplitN(url, ",", 2)
							mediaType := "image/jpeg"
							data := ""
							if len(parts) == 2 {
								meta := strings.TrimPrefix(parts[0], "data:")
								meta = strings.TrimSuffix(meta, ";base64")
								mediaType = meta
								data = parts[1]
							}
							blocks = append(blocks, talContentBlock{
								Type: "image",
								Source: &talImageSource{
									Type:      "base64",
									MediaType: mediaType,
									Data:      data,
								},
							})
						}
					}
				}
				talMessages = append(talMessages, talMessage{Role: "user", Content: blocks})
			} else {
				talMessages = append(talMessages, talMessage{Role: "user", Content: msg.Content})
			}
		case schema.Assistant:
			talMessages = append(talMessages, talMessage{Role: "assistant", Content: msg.Content})
		}
	}

	req.Messages = talMessages
	return req
}
