package engine

import (
	"context"
	"fmt"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/config"
)

// AwakenEngine handles card recognition via multimodal AI.
type AwakenEngine struct {
	chatModel  einomodel.ChatModel
	promptPath string
	skillsDir  string
	retryCount int
}

func NewAwakenEngine(ctx context.Context, cfg *config.EngineConfig) (*AwakenEngine, error) {
	nodeCfg, ok := cfg.Nodes["recognize_card"]
	if !ok {
		return nil, fmt.Errorf("missing 'recognize_card' node config")
	}
	cm, err := NewChatModelForNode(ctx, &nodeCfg)
	if err != nil {
		return nil, fmt.Errorf("create recognize_card model: %w", err)
	}

	promptPath := fmt.Sprintf("%s/card_recognize.md", cfg.PromptsDir)
	return &AwakenEngine{
		chatModel:  cm,
		promptPath: promptPath,
		skillsDir:  cfg.SkillsDir,
		retryCount: cfg.RetryCount,
	}, nil
}

// Recognize runs the multimodal recognition pipeline with retry.
// imageURL is optional — if provided, it will be sent directly to the model instead of base64.
func (e *AwakenEngine) Recognize(ctx context.Context, imageBase64, mimeType, imageURL string) (*AwakenOutput, error) {
	input := &AwakenInput{
		ImageBase64: imageBase64,
		ImageURL:    imageURL,
		MIMEType:    mimeType,
		SkillsDir:   e.skillsDir,
		PromptPath:  e.promptPath,
	}

	messages, err := BuildRecognizeMessages(input)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= e.retryCount; attempt++ {
		resp, err := e.chatModel.Generate(ctx, messages)
		if err != nil {
			lastErr = err
			continue
		}

		result, err := ParseRecognizeResponse(resp.Content)
		if err != nil {
			lastErr = err
			continue
		}

		presetFile := MergePersona(e.skillsDir, result)
		return &AwakenOutput{
			RecognizeResult: result,
			PresetSkillFile: presetFile,
		}, nil
	}
	return nil, fmt.Errorf("recognize failed after %d attempts: %w", e.retryCount+1, lastErr)
}

// BuildAwakenGraph creates a compiled Eino Graph for the awaken pipeline (for demonstration).
func BuildAwakenGraph(ctx context.Context, chatModel einomodel.ChatModel, promptPath, skillsDir string) (compose.Runnable[*AwakenInput, *AwakenOutput], error) {
	graph := compose.NewGraph[*AwakenInput, *AwakenOutput]()

	recognizeFn := compose.InvokableLambda(func(ctx context.Context, input *AwakenInput) (*schema.Message, error) {
		messages, err := BuildRecognizeMessages(input)
		if err != nil {
			return nil, err
		}
		return chatModel.Generate(ctx, messages)
	})

	mergeFn := compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*AwakenOutput, error) {
		result, err := ParseRecognizeResponse(msg.Content)
		if err != nil {
			return nil, err
		}
		presetFile := MergePersona(skillsDir, result)
		return &AwakenOutput{
			RecognizeResult: result,
			PresetSkillFile: presetFile,
		}, nil
	})

	_ = graph.AddLambdaNode("recognize", recognizeFn)
	_ = graph.AddLambdaNode("merge", mergeFn)
	_ = graph.AddEdge(compose.START, "recognize")
	_ = graph.AddEdge("recognize", "merge")
	_ = graph.AddEdge("merge", compose.END)

	return graph.Compile(ctx)
}
