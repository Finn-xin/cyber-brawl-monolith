package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/model"
)

// AwakenInput is the input to the awaken graph.
type AwakenInput struct {
	ImageBase64 string
	ImageURL    string // If set, use URL directly instead of base64
	MIMEType    string
	SkillsDir   string
	PromptPath  string
}

// AwakenOutput is the output from the awaken graph.
type AwakenOutput struct {
	RecognizeResult *model.RecognizeResult
	PresetSkillFile string
}

// BuildRecognizeMessages constructs the multimodal messages for the recognition node.
func BuildRecognizeMessages(input *AwakenInput) ([]*schema.Message, error) {
	promptContent, err := os.ReadFile(input.PromptPath)
	if err != nil {
		return nil, fmt.Errorf("read recognize prompt: %w", err)
	}

	// Always use base64 data URL (API does not support URL sources)
	imageDataURL := fmt.Sprintf("data:%s;base64,%s", input.MIMEType, input.ImageBase64)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: string(promptContent),
		},
		{
			Role: schema.User,
			MultiContent: []schema.ChatMessagePart{
				{
					Type: schema.ChatMessagePartTypeImageURL,
					ImageURL: &schema.ChatMessageImageURL{
						URL:    imageDataURL,
						Detail: schema.ImageURLDetailAuto,
					},
				},
				{
					Type: schema.ChatMessagePartTypeText,
					Text: "请识别这张卡牌并生成战斗人设。",
				},
			},
		},
	}
	return messages, nil
}

// ParseRecognizeResponse parses the LLM response into a RecognizeResult.
func ParseRecognizeResponse(content string) (*model.RecognizeResult, error) {
	cleaned := strings.TrimSpace(content)
	// Strip markdown code block if present
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		start, end := 1, len(lines)-1
		if end > start {
			cleaned = strings.Join(lines[start:end], "\n")
		}
	}
	var result model.RecognizeResult
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		maxLen := len(content)
		if maxLen > 200 {
			maxLen = 200
		}
		return nil, fmt.Errorf("parse recognize response: %w (raw: %s)", err, content[:maxLen])
	}
	return &result, nil
}

// MergePersona checks for preset skill files and merges with AI-generated result.
func MergePersona(skillsDir string, result *model.RecognizeResult) (presetFile string) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		content, err := os.ReadFile(filepath.Join(skillsDir, e.Name()))
		if err != nil {
			continue
		}
		if strings.Contains(string(content), result.CardName) {
			return e.Name()
		}
	}
	return ""
}
