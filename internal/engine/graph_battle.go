package engine

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/config"
	"cyber-brawl-monolith/internal/damage"
	internalModel "cyber-brawl-monolith/internal/model"
)

// BattleEngine handles AI-powered battle generation.
type BattleEngine struct {
	chatModel  model.ChatModel
	promptPath string
	retryCount int
	baseHP     int
}

func NewBattleEngine(ctx context.Context, cfg *config.EngineConfig, baseHP int) (*BattleEngine, error) {
	nodeCfg, ok := cfg.Nodes["generate_battle"]
	if !ok {
		return nil, fmt.Errorf("missing 'generate_battle' node config")
	}
	cm, err := NewChatModelForNode(ctx, &nodeCfg)
	if err != nil {
		return nil, fmt.Errorf("create generate_battle model: %w", err)
	}

	promptPath := fmt.Sprintf("%s/battle_engine.md", cfg.PromptsDir)
	return &BattleEngine{
		chatModel:  cm,
		promptPath: promptPath,
		retryCount: cfg.RetryCount,
		baseHP:     baseHP,
	}, nil
}

// GenerateBattle runs the battle generation pipeline with retry.
func (e *BattleEngine) GenerateBattle(ctx context.Context, cardA, cardB *internalModel.UserCard) (*BattleOutput, error) {
	// Pre-calculate round presets
	presets := damage.GeneratePresets(cardA, cardB, 10)

	input := &BattleInput{
		CardA:      cardA,
		CardB:      cardB,
		PromptPath: e.promptPath,
		Presets:    presets,
	}

	messages, err := BuildBattlePromptMessages(input)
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

		reports, easterEgg, err := ParseBattleResponse(resp.Content)
		if err != nil {
			lastErr = err
			// Add format hint for retry
			messages = append(messages, &schema.Message{
				Role:    schema.Assistant,
				Content: resp.Content,
			}, &schema.Message{
				Role:    schema.User,
				Content: "输出格式错误，请严格按照JSON格式重新输出，不要包含任何多余文字。",
			})
			continue
		}

		// Validate and clamp damage against presets
		reports = validateDamageAgainstPresets(reports, presets)

		// Enrich reports with element info from presets
		enrichReportsWithElement(reports, presets)

		// Validate HP tracking: trim rounds after someone dies
		reports = ValidateAndTrimReports(reports, cardA.CardName, e.baseHP)
		winnerID := DetermineWinner(reports, cardA, cardB, e.baseHP)
		return &BattleOutput{
			Reports:      reports,
			WinnerCardID: winnerID,
			EasterEgg:    easterEgg,
		}, nil
	}
	return nil, fmt.Errorf("battle generation failed after %d attempts: %w", e.retryCount+1, lastErr)
}

// BuildBattleGraph creates a compiled Eino Graph for the battle pipeline (for demonstration).
func BuildBattleGraph(ctx context.Context, chatModel model.ChatModel, promptPath string) (compose.Runnable[*BattleInput, *BattleOutput], error) {
	graph := compose.NewGraph[*BattleInput, *BattleOutput]()

	generateFn := compose.InvokableLambda(func(ctx context.Context, input *BattleInput) (*schema.Message, error) {
		input.PromptPath = promptPath
		messages, err := BuildBattlePromptMessages(input)
		if err != nil {
			return nil, err
		}
		return chatModel.Generate(ctx, messages)
	})

	parseFn := compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*BattleOutput, error) {
		reports, easterEgg, err := ParseBattleResponse(msg.Content)
		if err != nil {
			return nil, err
		}
		return &BattleOutput{Reports: reports, EasterEgg: easterEgg}, nil
	})

	_ = graph.AddLambdaNode("generate", generateFn)
	_ = graph.AddLambdaNode("parse", parseFn)
	_ = graph.AddEdge(compose.START, "generate")
	_ = graph.AddEdge("generate", "parse")
	_ = graph.AddEdge("parse", compose.END)

	return graph.Compile(ctx)
}
