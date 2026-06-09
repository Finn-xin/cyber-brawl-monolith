package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"cyber-brawl-monolith/internal/config"
	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"

	"github.com/cloudwego/eino/schema"
)

const migratePrompt = `你是卡牌属性分配专家。给定一张已有卡牌的信息，为其分配赛博属性和技能数值。

赛博属性说明：
- emp（电磁）：与电力、科技、闪电、电子相关
- bio（生化）：与生物、自然、毒素、变异相关
- qtm（量子）：与时空、维度、精神、幻术、魔法相关
- mech（机械）：与机器、武器、工程、物理力量相关
- dark（暗能）：与暗黑、死亡、诅咒、混沌相关

约束：
- 3个攻击技能power总和在180-240之间，单个40-100
- 2个防御技能power总和在50-70之间，单个15-40
- 至少1个攻击技能element与卡牌主element一致

严格按JSON输出，无多余文字：
{"element":"emp|bio|qtm|mech|dark","skills":[{"name":"原名","description":"原描述","power":数值,"element":"属性"}],"defense_skills":[{"name":"原名","description":"原描述","power":数值,"element":"属性"}]}`

type MigrateResult struct {
	Element       string        `json:"element"`
	Skills        []model.Skill `json:"skills"`
	DefenseSkills []model.Skill `json:"defense_skills"`
}

func main() {
	cfgPath := "configs/config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	sqlite, err := store.NewSQLiteStore(cfg.Storage.SQLitePath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer sqlite.Close()

	ctx := context.Background()
	nodeCfg, ok := cfg.Engine.Nodes["generate_battle"]
	if !ok {
		log.Fatalf("missing 'generate_battle' node config")
	}
	chatModel, err := engine.NewChatModelForNode(ctx, &nodeCfg)
	if err != nil {
		log.Fatalf("create chat model: %v", err)
	}

	// Get all cards without element using ListAllUserCards
	cards, err := sqlite.ListAllUserCards()
	if err != nil {
		log.Fatalf("list cards: %v", err)
	}

	migrated := 0
	for _, card := range cards {
		if card.Element != "" {
			continue // already has element
		}

		log.Printf("Migrating card: %s (%s)", card.CardName, card.ID)

		skillsJSON, _ := json.Marshal(card.Skills)
		defSkillsJSON, _ := json.Marshal(card.DefenseSkills)
		userMsg := fmt.Sprintf("卡牌: %s\n人设: %s\n攻击技能: %s\n防御技能: %s",
			card.CardName, card.Persona, string(skillsJSON), string(defSkillsJSON))

		messages := []*schema.Message{
			{Role: schema.System, Content: migratePrompt},
			{Role: schema.User, Content: userMsg},
		}

		resp, err := chatModel.Generate(ctx, messages)
		if err != nil {
			log.Printf("  ERROR: %v, skipping", err)
			continue
		}

		var result MigrateResult
		if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
			log.Printf("  ERROR parsing response: %v, skipping", err)
			continue
		}

		newSkillsJSON, _ := json.Marshal(result.Skills)
		newDefSkillsJSON, _ := json.Marshal(result.DefenseSkills)

		if err := sqlite.UpdateUserCardElement(card.ID, result.Element, string(newSkillsJSON), string(newDefSkillsJSON)); err != nil {
			log.Printf("  ERROR updating: %v", err)
			continue
		}

		log.Printf("  OK: element=%s", result.Element)
		migrated++
		time.Sleep(500 * time.Millisecond) // rate limit
	}

	log.Printf("Migration complete: %d cards updated", migrated)
}
