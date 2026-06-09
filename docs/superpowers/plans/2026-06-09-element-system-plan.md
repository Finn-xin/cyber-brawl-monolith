# 赛博五行属性系统 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a cyber-themed elemental advantage system (5 elements) and numerical skill values to the battle system, transitioning from pure AI narrative damage to formula-driven + AI narrative hybrid.

**Architecture:** Backend adds an `element` package for type advantage logic and a `damage` package for preset calculation. The battle engine pre-calculates round damage presets and passes them as constraints to the AI prompt. AI generates narrative within those constraints; backend validates and clamps results.

**Tech Stack:** Go, SQLite, cloudwego/eino, Vue 3, TypeScript, Vite

---

## File Structure

| File | Responsibility |
|------|---------------|
| Create: `internal/element/element.go` | Element constants, advantage map, multiplier function |
| Create: `internal/damage/preset.go` | Round preset calculation (formula logic) |
| Modify: `internal/model/card.go` | Add `Power`/`Element` to Skill, `Element` to UserCard |
| Modify: `internal/model/battle.go` | Add `SkillElement`/`ElementAdvantage` to RoundReport |
| Modify: `internal/store/sqlite.go` | Add `element` column migration, update scan/create queries |
| Modify: `internal/engine/nodes_battle.go` | Update `formatCardForPrompt`, `BuildBattlePromptMessages` to include presets |
| Modify: `internal/engine/graph_battle.go` | Pass presets to engine, validate damage post-AI |
| Modify: `assets/core_prompts/card_recognize.md` | Add element/power output requirements |
| Modify: `assets/core_prompts/battle_engine.md` | Add element info + round presets section |
| Modify: `internal/service/battle_service.go` | Add element to `CardBrief` |
| Modify: `web/src/api/index.ts` | Add `power`/`element` to Skill, `element` to UserCard/BattleCardBrief/RoundReport |
| Modify: `web/src/components/BattleRound.vue` | Show element icon + advantage markers |
| Modify: `web/src/views/Battle.vue` | Show element badges in intro + stage |
| Create: `web/src/game/elements.ts` | Element config (icons, colors, names, advantage map) |

---

### Task 1: Element Package (Backend Core)

**Files:**
- Create: `internal/element/element.go`

- [ ] **Step 1: Create the element package with constants and logic**

```go
// internal/element/element.go
package element

// Valid element codes
const (
	EMP  = "emp"  // 电磁 (金)
	BIO  = "bio"  // 生化 (木)
	QTM  = "qtm"  // 量子 (水)
	MECH = "mech" // 机械 (火)
	DARK = "dark" // 暗能 (土)
)

// AllElements lists all valid element codes.
var AllElements = []string{EMP, BIO, QTM, MECH, DARK}

// Advantage maps attacker element to the element it beats.
// EMP→BIO→DARK→MECH→QTM→EMP
var Advantage = map[string]string{
	EMP:  BIO,
	BIO:  DARK,
	DARK: MECH,
	MECH: QTM,
	QTM:  EMP,
}

const (
	MultAdvantage    = 1.5
	MultDisadvantage = 0.7
	MultNeutral      = 1.0
)

// GetMultiplier returns the damage multiplier for attackElement vs defenderElement.
func GetMultiplier(attackElement, defenderElement string) float64 {
	if attackElement == "" || defenderElement == "" {
		return MultNeutral
	}
	if Advantage[attackElement] == defenderElement {
		return MultAdvantage
	}
	if Advantage[defenderElement] == attackElement {
		return MultDisadvantage
	}
	return MultNeutral
}

// GetAdvantageType returns "advantage", "disadvantage", or "neutral".
func GetAdvantageType(attackElement, defenderElement string) string {
	if attackElement == "" || defenderElement == "" {
		return "neutral"
	}
	if Advantage[attackElement] == defenderElement {
		return "advantage"
	}
	if Advantage[defenderElement] == attackElement {
		return "disadvantage"
	}
	return "neutral"
}

// IsValid checks if an element code is valid.
func IsValid(e string) bool {
	for _, v := range AllElements {
		if v == e {
			return true
		}
	}
	return e == "" // empty is acceptable (legacy cards)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./internal/element/`
Expected: No output (success)

- [ ] **Step 3: Commit**

```bash
git add internal/element/element.go
git commit -m "feat: add element package with cyber five-element advantage system"
```

---

### Task 2: Update Data Models

**Files:**
- Modify: `internal/model/card.go`
- Modify: `internal/model/battle.go`

- [ ] **Step 1: Add Power and Element to Skill struct, Element to UserCard**

In `internal/model/card.go`, replace the `Skill` struct and add `Element` field to `UserCard`:

```go
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Power       int    `json:"power,omitempty"`
	Element     string `json:"element,omitempty"`
}

type UserCard struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	CardID         string    `json:"card_id"`
	CardName       string    `json:"card_name"`
	Persona        string    `json:"persona"`
	Skills         []Skill   `json:"skills"`
	DefenseSkills  []Skill   `json:"defense_skills"`
	TrashTalkStyle string    `json:"trash_talk_style"`
	ImageURL       string    `json:"image_url"`
	Score          int       `json:"score"`
	Element        string    `json:"element"`
	AwakenedAt     time.Time `json:"awakened_at"`
}
```

Also add `Element` to `RecognizeResult`:

```go
type RecognizeResult struct {
	CardName        string   `json:"card_name"`
	CardIdentity    string   `json:"card_identity"`
	Element         string   `json:"element"`
	Persona         string   `json:"persona"`
	Skills          []Skill  `json:"skills"`
	DefenseSkills   []Skill  `json:"defense_skills"`
	TrashTalkStyle  string   `json:"trash_talk_style"`
	SampleTrashTalk []string `json:"sample_trash_talks"`
}
```

- [ ] **Step 2: Add SkillElement and ElementAdvantage to RoundReport**

In `internal/model/battle.go`, add two fields to `RoundReport`:

```go
type RoundReport struct {
	Round            int    `json:"round"`
	Attacker         string `json:"attacker"`
	Action           string `json:"action"`
	TrashTalk        string `json:"trash_talk"`
	Damage           int    `json:"damage"`
	Defense          string `json:"defense,omitempty"`
	DefenseTalk      string `json:"defense_talk,omitempty"`
	FinalDamage      int    `json:"final_damage"`
	AttackerHP       int    `json:"attacker_hp"`
	DefenderHP       int    `json:"defender_hp"`
	SkillElement     string `json:"skill_element,omitempty"`
	ElementAdvantage string `json:"element_advantage,omitempty"` // "advantage" | "disadvantage" | "neutral"
}
```

- [ ] **Step 3: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 4: Commit**

```bash
git add internal/model/card.go internal/model/battle.go
git commit -m "feat: add element and power fields to Skill, UserCard, RoundReport"
```

---

### Task 3: SQLite Schema Migration & Store Updates

**Files:**
- Modify: `internal/store/sqlite.go`

- [ ] **Step 1: Add element column migration**

In the `migrate()` function, after the existing `ALTER TABLE` lines (around line 79), add:

```go
// Migration: add element column to user_cards
s.db.Exec(`ALTER TABLE user_cards ADD COLUMN element TEXT NOT NULL DEFAULT ''`)
```

- [ ] **Step 2: Update CreateUserCard to include element**

Update the `CreateUserCard` function's INSERT statement:

```go
func (s *SQLiteStore) CreateUserCard(uc *model.UserCard) error {
	if uc.ID == "" {
		uc.ID = "uc_" + uuid.New().String()[:8]
	}
	skillsJSON, _ := json.Marshal(uc.Skills)
	defenseSkillsJSON, _ := json.Marshal(uc.DefenseSkills)
	_, err := s.db.Exec(
		`INSERT INTO user_cards (id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uc.ID, uc.UserID, uc.CardID, uc.CardName, uc.Persona,
		string(skillsJSON), string(defenseSkillsJSON), uc.TrashTalkStyle, uc.ImageURL, uc.Score, uc.Element, time.Now(),
	)
	return err
}
```

- [ ] **Step 3: Update all SELECT queries and scanUserCard to include element**

Update all SELECT queries for user_cards to add `element` column. Update `scanUserCard`:

```go
func scanUserCard(s scanner) (*model.UserCard, error) {
	var uc model.UserCard
	var skillsJSON, defenseSkillsJSON string
	if err := s.Scan(
		&uc.ID, &uc.UserID, &uc.CardID, &uc.CardName,
		&uc.Persona, &skillsJSON, &defenseSkillsJSON, &uc.TrashTalkStyle,
		&uc.ImageURL, &uc.Score, &uc.Element, &uc.AwakenedAt,
	); err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(skillsJSON), &uc.Skills)
	json.Unmarshal([]byte(defenseSkillsJSON), &uc.DefenseSkills)
	return &uc, nil
}
```

All queries (`GetUserCard`, `ListUserCards`, `GetRandomUserCard`) need `element` added to the SELECT column list:

```sql
SELECT id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at
FROM user_cards ...
```

- [ ] **Step 4: Add UpdateUserCardElement helper**

```go
func (s *SQLiteStore) UpdateUserCardElement(id string, element string, skillsJSON string, defenseSkillsJSON string) error {
	_, err := s.db.Exec(
		`UPDATE user_cards SET element = ?, skills_json = ?, defense_skills_json = ? WHERE id = ?`,
		element, skillsJSON, defenseSkillsJSON, id,
	)
	return err
}
```

- [ ] **Step 5: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 6: Commit**

```bash
git add internal/store/sqlite.go
git commit -m "feat: add element column to user_cards, update store queries"
```

---

### Task 4: Damage Preset Calculator

**Files:**
- Create: `internal/damage/preset.go`

- [ ] **Step 1: Create the damage preset package**

```go
// internal/damage/preset.go
package damage

import (
	"math"
	"math/rand"

	"cyber-brawl-monolith/internal/element"
	"cyber-brawl-monolith/internal/model"
)

// RoundPreset holds the pre-calculated damage constraints for one round.
type RoundPreset struct {
	Round         int    `json:"round"`
	AttackerName  string `json:"attacker_name"`
	SkillName     string `json:"skill_name"`
	SkillElement  string `json:"skill_element"`
	MinDamage     int    `json:"min_damage"`
	MaxDamage     int    `json:"max_damage"`
	BaseDamage    int    `json:"base_damage"`
	IsDefense     bool   `json:"is_defense"`
	DefenseSkill  string `json:"defense_skill,omitempty"`
	DefenseShield int    `json:"defense_shield,omitempty"`
}

// GeneratePresets pre-calculates round presets for a battle.
// It alternates attackers (A attacks odd rounds, B attacks even rounds)
// and generates enough rounds to ensure one side can reach 0 HP.
func GeneratePresets(cardA, cardB *model.UserCard, maxRounds int) []RoundPreset {
	if maxRounds <= 0 {
		maxRounds = 10
	}

	presets := make([]RoundPreset, 0, maxRounds)
	for i := 0; i < maxRounds; i++ {
		var attacker, defender *model.UserCard
		if i%2 == 0 {
			attacker, defender = cardA, cardB
		} else {
			attacker, defender = cardB, cardA
		}

		// Pick random attack skill
		skill := pickRandomSkill(attacker.Skills)
		if skill == nil {
			// Fallback: generate a default
			skill = &model.Skill{Name: "普通攻击", Power: 60, Element: attacker.Element}
		}

		// Calculate base damage with element multiplier
		mult := element.GetMultiplier(skill.Element, defender.Element)
		baseDamage := int(math.Round(float64(skill.Power) * mult))

		// Determine if defense triggers (40% chance)
		isDefense := rand.Float64() < 0.4
		defenseSkill := ""
		defenseShield := 0

		if isDefense && len(defender.DefenseSkills) > 0 {
			ds := pickRandomSkill(defender.DefenseSkills)
			if ds != nil {
				defenseSkill = ds.Name
				defenseShield = ds.Power
				baseDamage = baseDamage - defenseShield
				if baseDamage < 5 {
					baseDamage = 5
				}
			} else {
				isDefense = false
			}
		} else {
			isDefense = false
		}

		// Calculate min/max with ±15% variance
		minDmg := int(math.Round(float64(baseDamage) * 0.85))
		maxDmg := int(math.Round(float64(baseDamage) * 1.15))

		// Clamp
		if minDmg < 5 {
			minDmg = 5
		}
		if maxDmg > 55 {
			maxDmg = 55
		}
		if minDmg > maxDmg {
			minDmg = maxDmg
		}

		presets = append(presets, RoundPreset{
			Round:         i + 1,
			AttackerName:  attacker.CardName,
			SkillName:     skill.Name,
			SkillElement:  skill.Element,
			MinDamage:     minDmg,
			MaxDamage:     maxDmg,
			BaseDamage:    baseDamage,
			IsDefense:     isDefense,
			DefenseSkill:  defenseSkill,
			DefenseShield: defenseShield,
		})
	}
	return presets
}

// ClampDamage clamps an AI-returned damage to the preset range.
func ClampDamage(damage, min, max int) int {
	if damage < min {
		return min
	}
	if damage > max {
		return max
	}
	return damage
}

func pickRandomSkill(skills []model.Skill) *model.Skill {
	if len(skills) == 0 {
		return nil
	}
	return &skills[rand.Intn(len(skills))]
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./internal/damage/`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add internal/damage/preset.go
git commit -m "feat: add damage preset calculator with element multiplier formula"
```

---

### Task 5: Update Battle Engine (Prompt Construction + Validation)

**Files:**
- Modify: `internal/engine/nodes_battle.go`
- Modify: `internal/engine/graph_battle.go`

- [ ] **Step 1: Update BattleInput to include presets**

In `internal/engine/nodes_battle.go`, update `BattleInput`:

```go
type BattleInput struct {
	CardA      *model.UserCard
	CardB      *model.UserCard
	PromptPath string
	Presets    []damage.RoundPreset // Add this field
}
```

Add the import for `"cyber-brawl-monolith/internal/damage"` and `"cyber-brawl-monolith/internal/element"`.

- [ ] **Step 2: Update formatCardForPrompt to include element info**

```go
func formatCardForPrompt(uc *model.UserCard) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("名称：%s\n", uc.CardName))
	sb.WriteString(fmt.Sprintf("主属性：%s\n", elementDisplayName(uc.Element)))
	sb.WriteString(fmt.Sprintf("性格：%s\n", uc.Persona))
	sb.WriteString("攻击招式：\n")
	for _, s := range uc.Skills {
		sb.WriteString(fmt.Sprintf("- %s（%s, 威力%d）：%s\n", s.Name, elementDisplayName(s.Element), s.Power, s.Description))
	}
	sb.WriteString("防御招式：\n")
	for _, s := range uc.DefenseSkills {
		sb.WriteString(fmt.Sprintf("- %s（%s, 减伤%d）：%s\n", s.Name, elementDisplayName(s.Element), s.Power, s.Description))
	}
	if len(uc.DefenseSkills) == 0 {
		sb.WriteString("- 无特殊防御招式\n")
	}
	sb.WriteString(fmt.Sprintf("垃圾话风格：%s\n", uc.TrashTalkStyle))
	return sb.String()
}

func elementDisplayName(e string) string {
	switch e {
	case "emp":
		return "⚡电磁(EMP)"
	case "bio":
		return "🧬生化(BIO)"
	case "qtm":
		return "🌀量子(QTM)"
	case "mech":
		return "⚙️机械(MECH)"
	case "dark":
		return "🔮暗能(DARK)"
	default:
		return "无属性"
	}
}
```

- [ ] **Step 3: Update BuildBattlePromptMessages to include presets**

```go
func BuildBattlePromptMessages(input *BattleInput) ([]*schema.Message, error) {
	promptContent, err := os.ReadFile(input.PromptPath)
	if err != nil {
		return nil, fmt.Errorf("read battle prompt: %w", err)
	}

	cardADesc := formatCardForPrompt(input.CardA)
	cardBDesc := formatCardForPrompt(input.CardB)

	// Build element advantage summary
	advantageSummary := buildAdvantageSummary(input.CardA, input.CardB)

	// Build round presets section
	presetSection := buildPresetSection(input.Presets)

	userContent := fmt.Sprintf("卡牌A人设：\n%s\n卡牌B人设：\n%s\n\n%s\n\n%s\n\n请开始对决。",
		cardADesc, cardBDesc, advantageSummary, presetSection)

	messages := []*schema.Message{
		{Role: schema.System, Content: string(promptContent)},
		{Role: schema.User, Content: userContent},
	}
	return messages, nil
}

func buildAdvantageSummary(cardA, cardB *model.UserCard) string {
	var sb strings.Builder
	sb.WriteString("## 属性信息\n")
	sb.WriteString(fmt.Sprintf("- Card A「%s」主属性: %s\n", cardA.CardName, elementDisplayName(cardA.Element)))
	sb.WriteString(fmt.Sprintf("- Card B「%s」主属性: %s\n", cardB.CardName, elementDisplayName(cardB.Element)))

	advType := element.GetAdvantageType(cardA.Element, cardB.Element)
	switch advType {
	case "advantage":
		sb.WriteString(fmt.Sprintf("- 克制关系: A的%s属性克制B的%s属性 (同属性技能伤害x1.5)\n", elementDisplayName(cardA.Element), elementDisplayName(cardB.Element)))
	case "disadvantage":
		sb.WriteString(fmt.Sprintf("- 克制关系: B的%s属性克制A的%s属性 (同属性技能伤害x1.5)\n", elementDisplayName(cardB.Element), elementDisplayName(cardA.Element)))
	default:
		sb.WriteString("- 无直接属性克制关系\n")
	}
	return sb.String()
}

func buildPresetSection(presets []damage.RoundPreset) string {
	var sb strings.Builder
	sb.WriteString("## 回合预算（必须严格遵守伤害范围）\n")
	for _, p := range presets {
		defense := "无防御"
		if p.IsDefense {
			defense = fmt.Sprintf("防御=%s(减伤%d)", p.DefenseSkill, p.DefenseShield)
		}
		sb.WriteString(fmt.Sprintf("Round %d: 攻击者=%s, 技能=%s(%s), 伤害范围=[%d, %d], %s\n",
			p.Round, p.AttackerName, p.SkillName, p.SkillElement, p.MinDamage, p.MaxDamage, defense))
	}
	return sb.String()
}
```

- [ ] **Step 4: Update GenerateBattle to use presets and validate damage**

In `internal/engine/graph_battle.go`, update `GenerateBattle`:

```go
import (
	// existing imports...
	"cyber-brawl-monolith/internal/damage"
)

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

		// Validate HP tracking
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
```

- [ ] **Step 5: Add validation and enrichment helpers**

In `internal/engine/nodes_battle.go`, add:

```go
// validateDamageAgainstPresets clamps AI damage values to preset ranges.
func validateDamageAgainstPresets(reports []model.RoundReport, presets []damage.RoundPreset) []model.RoundReport {
	for i := range reports {
		if i >= len(presets) {
			break
		}
		p := presets[i]
		// Clamp the damage/final_damage
		if p.IsDefense {
			reports[i].Damage = damage.ClampDamage(reports[i].Damage, p.MinDamage+p.DefenseShield, p.MaxDamage+p.DefenseShield)
			reports[i].FinalDamage = damage.ClampDamage(reports[i].FinalDamage, p.MinDamage, p.MaxDamage)
		} else {
			reports[i].FinalDamage = damage.ClampDamage(reports[i].FinalDamage, p.MinDamage, p.MaxDamage)
			if reports[i].Damage == 0 {
				reports[i].Damage = reports[i].FinalDamage
			}
		}
	}
	return reports
}

// enrichReportsWithElement adds SkillElement and ElementAdvantage from presets.
func enrichReportsWithElement(reports []model.RoundReport, presets []damage.RoundPreset) {
	for i := range reports {
		if i >= len(presets) {
			break
		}
		reports[i].SkillElement = presets[i].SkillElement
		// Determine advantage: we check skill element vs the defender element
		// The defender's element isn't stored in presets directly, but we can derive from context
		// For simplicity, we determine this based on the preset's multiplier range
		if presets[i].BaseDamage > 0 {
			skillPower := 0
			// Approximate: if base > power, it was advantage (mult>1)
			// This is imprecise so we pass the advantage type from the preset calculation
			reports[i].ElementAdvantage = "neutral"
		}
	}
}
```

Actually, let's refactor: add `ElementAdvantage` field directly to `RoundPreset` so enrichment is straightforward.

Update `internal/damage/preset.go` — add `ElementAdvantage string` to `RoundPreset` struct and set it in `GeneratePresets`:

```go
type RoundPreset struct {
	Round            int    `json:"round"`
	AttackerName     string `json:"attacker_name"`
	SkillName        string `json:"skill_name"`
	SkillElement     string `json:"skill_element"`
	MinDamage        int    `json:"min_damage"`
	MaxDamage        int    `json:"max_damage"`
	BaseDamage       int    `json:"base_damage"`
	IsDefense        bool   `json:"is_defense"`
	DefenseSkill     string `json:"defense_skill,omitempty"`
	DefenseShield    int    `json:"defense_shield,omitempty"`
	ElementAdvantage string `json:"element_advantage"` // "advantage" | "disadvantage" | "neutral"
}
```

And in `GeneratePresets`, after calculating mult:

```go
elemAdv := element.GetAdvantageType(skill.Element, defender.Element)
// ...
presets = append(presets, RoundPreset{
	// ...existing fields...
	ElementAdvantage: elemAdv,
})
```

Then the `enrichReportsWithElement` simplifies to:

```go
func enrichReportsWithElement(reports []model.RoundReport, presets []damage.RoundPreset) {
	for i := range reports {
		if i >= len(presets) {
			break
		}
		reports[i].SkillElement = presets[i].SkillElement
		reports[i].ElementAdvantage = presets[i].ElementAdvantage
	}
}
```

- [ ] **Step 6: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 7: Commit**

```bash
git add internal/engine/nodes_battle.go internal/engine/graph_battle.go internal/damage/preset.go
git commit -m "feat: integrate element presets into battle engine with damage validation"
```

---

### Task 6: Update AI Prompts

**Files:**
- Modify: `assets/core_prompts/card_recognize.md`
- Modify: `assets/core_prompts/battle_engine.md`

- [ ] **Step 1: Update card_recognize.md**

Replace the content of `assets/core_prompts/card_recognize.md`:

```markdown
你是一个卡牌/手办/盲盒识别专家和角色设定师。

用户会上传一张实体卡牌、手办或盲盒的照片。请完成以下任务：

1. 识别照片中的角色/IP 身份
2. 基于识别结果，生成一份完整的"赛博乱斗"战斗人设（包含属性、攻击招式和防御招式）

【赛博属性系统】
每张卡牌有一个主属性，从以下5种中选最匹配角色特征的：
- emp（电磁）：与电力、科技、闪电、电子相关的角色
- bio（生化）：与生物、自然、毒素、变异、植物相关的角色
- qtm（量子）：与时空、维度、精神、幻术、魔法相关的角色
- mech（机械）：与机器、武器、工程、物理力量相关的角色
- dark（暗能）：与暗黑、死亡、诅咒、混沌、阴影相关的角色

【设计原则】
- 攻击招式：符合角色原著设定的进攻手段，3个，每个有威力值(power: 40-100)和属性(element)
- 防御招式：符合角色特性的防御/闪避/格挡手段，2个，每个有减伤值(power: 15-40)和属性(element)
- 3个攻击技能power总和在180-240之间
- 2个防御技能power总和在50-70之间
- 至少1个攻击技能的element与卡牌主element一致
- 技能可以有跨属性技能（丰富策略性）

【输出要求】严格按以下 JSON 格式输出，不要包含任何多余解释：
{
  "card_name": "角色名称",
  "card_identity": "角色出处和身份简介（一句话）",
  "element": "emp|bio|qtm|mech|dark",
  "persona": "性格特征描述（50字内）",
  "skills": [
    {"name": "攻击招式1", "description": "招式描述（20字内）", "power": 75, "element": "emp"},
    {"name": "攻击招式2", "description": "招式描述（20字内）", "power": 80, "element": "emp"},
    {"name": "攻击招式3", "description": "招式描述（20字内）", "power": 65, "element": "dark"}
  ],
  "defense_skills": [
    {"name": "防御招式1", "description": "防御描述（20字内）", "power": 30, "element": "qtm"},
    {"name": "防御招式2", "description": "防御描述（20字内）", "power": 25, "element": "emp"}
  ],
  "trash_talk_style": "垃圾话风格描述（20字内）",
  "sample_trash_talks": ["示例垃圾话1", "示例垃圾话2"]
}
```

- [ ] **Step 2: Update battle_engine.md**

Add the following section before the 【输出格式】 section in `assets/core_prompts/battle_engine.md`. Insert after rule 10 (垃圾话要结合网络热梗...):

```markdown
11. **属性克制叙事**：当攻击技能的属性克制防守方时(标注为advantage)，垃圾话和招式描述要体现属性优势（如"电磁脉冲轻松穿透了生化护甲！"）。被克制时(disadvantage)要体现劣势（如"生化攻击对电磁体系效果减弱..."）。
12. **伤害预算**：用户消息中会提供每回合的伤害范围[min, max]，damage字段必须严格在该范围内。如果该回合有防御，final_damage = damage - 防御减伤值（最低5）。

【重要】输出JSON中每条report新增两个字段：
- "skill_element": 该回合使用的技能属性代码(emp/bio/qtm/mech/dark)
- "element_advantage": 该回合的属性关系("advantage"/"disadvantage"/"neutral")
```

Also update the output format example to include the new fields:

```json
{"round":1,"attacker":"A名","action":"攻击招式","trash_talk":"攻击垃圾话","damage":25,"defense":"","defense_talk":"","final_damage":25,"attacker_hp":100,"defender_hp":75,"skill_element":"emp","element_advantage":"advantage"}
```

- [ ] **Step 3: Commit**

```bash
git add assets/core_prompts/card_recognize.md assets/core_prompts/battle_engine.md
git commit -m "feat: update AI prompts for element system and damage presets"
```

---

### Task 7: Update Battle Service (CardBrief + element)

**Files:**
- Modify: `internal/service/battle_service.go`

- [ ] **Step 1: Add Element to CardBrief**

```go
type CardBrief struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	HP       int    `json:"hp"`
	ImageURL string `json:"image_url"`
	Score    int    `json:"score"`
	Element  string `json:"element"`
}
```

- [ ] **Step 2: Update StartBattle to pass element in CardBrief**

In the return statement of `StartBattle`, add Element:

```go
return &BattleResult{
	BattleID:     battleID,
	MyCard:       CardBrief{ID: myCard.ID, Name: myCard.CardName, HP: 100, ImageURL: myCard.ImageURL, Score: myCard.Score, Element: myCard.Element},
	OpponentCard: CardBrief{ID: opponent.ID, Name: opponent.CardName, HP: 100, ImageURL: opponent.ImageURL, Score: opponent.Score, Element: opponent.Element},
	Reports:      battleOutput.Reports,
	Winner:       battleOutput.WinnerCardID,
	ScoreChange:  scoreChange,
	EasterEgg:    easterEgg,
}, nil
```

- [ ] **Step 3: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 4: Commit**

```bash
git add internal/service/battle_service.go
git commit -m "feat: add element field to CardBrief for frontend display"
```

---

### Task 8: Frontend Element Config

**Files:**
- Create: `web/src/game/elements.ts`

- [ ] **Step 1: Create element configuration file**

```typescript
// web/src/game/elements.ts

export type ElementCode = 'emp' | 'bio' | 'qtm' | 'mech' | 'dark'

export interface ElementInfo {
  code: ElementCode
  name: string
  icon: string
  color: string
}

export const ELEMENTS: Record<ElementCode, ElementInfo> = {
  emp:  { code: 'emp',  name: '电磁', icon: '⚡', color: '#3b82f6' },
  bio:  { code: 'bio',  name: '生化', icon: '🧬', color: '#22c55e' },
  qtm:  { code: 'qtm',  name: '量子', icon: '🌀', color: '#a855f7' },
  mech: { code: 'mech', name: '机械', icon: '⚙️', color: '#f59e0b' },
  dark: { code: 'dark', name: '暗能', icon: '🔮', color: '#ef4444' },
}

// Advantage chain: EMP→BIO→DARK→MECH→QTM→EMP
export const ADVANTAGE: Record<ElementCode, ElementCode> = {
  emp: 'bio',
  bio: 'dark',
  dark: 'mech',
  mech: 'qtm',
  qtm: 'emp',
}

export function getElementInfo(code: string): ElementInfo | null {
  return ELEMENTS[code as ElementCode] || null
}

export function getAdvantageType(attackElement: string, defenderElement: string): 'advantage' | 'disadvantage' | 'neutral' {
  if (!attackElement || !defenderElement) return 'neutral'
  if (ADVANTAGE[attackElement as ElementCode] === defenderElement) return 'advantage'
  if (ADVANTAGE[defenderElement as ElementCode] === attackElement) return 'disadvantage'
  return 'neutral'
}
```

- [ ] **Step 2: Commit**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web
git add src/game/elements.ts
git commit -m "feat: add frontend element config with icons, colors, and advantage logic"
```

---

### Task 9: Frontend API Types Update

**Files:**
- Modify: `web/src/api/index.ts`

- [ ] **Step 1: Update Skill interface**

```typescript
export interface Skill {
  name: string
  description: string
  power?: number
  element?: string
}
```

- [ ] **Step 2: Add element to UserCard**

```typescript
export interface UserCard {
  id: string
  user_id: string
  card_id: string
  card_name: string
  persona: string
  skills: Skill[]
  defense_skills?: Skill[]
  trash_talk_style: string
  image_url: string
  score: number
  element: string
  awakened_at: string
}
```

- [ ] **Step 3: Add element to BattleCardBrief**

```typescript
export interface BattleCardBrief {
  id: string
  name: string
  hp: number
  image_url: string
  score: number
  element: string
}
```

- [ ] **Step 4: Add element fields to RoundReport**

```typescript
export interface RoundReport {
  round: number
  attacker: string
  action: string
  trash_talk: string
  damage: number
  defense?: string
  defense_talk?: string
  final_damage: number
  attacker_hp: number
  defender_hp: number
  skill_element?: string
  element_advantage?: string // 'advantage' | 'disadvantage' | 'neutral'
}
```

- [ ] **Step 5: Commit**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web
git add src/api/index.ts
git commit -m "feat: update frontend API types with element fields"
```

---

### Task 10: Frontend BattleRound Element Display

**Files:**
- Modify: `web/src/components/BattleRound.vue`

- [ ] **Step 1: Import elements config and update template**

Add to `<script setup>`:

```typescript
import { getElementInfo } from '../game/elements'
```

Update the action line in the template to show element icon:

Replace:
```html
<div class="action-line">
  <span class="action-icon">⚔️</span>
  <span class="action-name">{{ report.action }}</span>
</div>
```

With:
```html
<div class="action-line">
  <span class="action-icon">{{ elementIcon }}</span>
  <span class="action-name">{{ report.action }}</span>
  <span v-if="report.element_advantage === 'advantage'" class="adv-badge up">▲</span>
  <span v-else-if="report.element_advantage === 'disadvantage'" class="adv-badge down">▼</span>
</div>
```

Add computed in script:
```typescript
import { computed } from 'vue'

const props = defineProps<{
  report: RoundReport
  phase: number
}>()

const elementIcon = computed(() => {
  const info = getElementInfo(props.report.skill_element || '')
  return info ? info.icon : '⚔️'
})
```

- [ ] **Step 2: Update damage display with advantage coloring**

In the damage section, apply advantage class:

```html
<div class="damage-section" v-if="phase >= 3">
  <div v-if="report.defense" class="damage-calc">
    <span class="original-damage">{{ report.damage }}</span>
    <span class="arrow">→</span>
    <span class="final-damage" :class="advantageClass">-{{ report.final_damage }} HP</span>
  </div>
  <div v-else class="damage-direct">
    <span class="final-damage" :class="advantageClass">-{{ report.final_damage || report.damage }} HP</span>
  </div>
</div>
```

Add computed:
```typescript
const advantageClass = computed(() => {
  if (props.report.element_advantage === 'advantage') return 'dmg-advantage'
  if (props.report.element_advantage === 'disadvantage') return 'dmg-disadvantage'
  return ''
})
```

- [ ] **Step 3: Add advantage styles**

```css
.adv-badge {
  font-size: 12px;
  font-weight: 700;
  margin-left: 4px;
}

.adv-badge.up {
  color: #fbbf24;
}

.adv-badge.down {
  color: #6b7280;
}

.dmg-advantage {
  color: #fbbf24 !important;
  text-shadow: 0 0 8px rgba(251, 191, 36, 0.4) !important;
}

.dmg-disadvantage {
  color: #6b7280 !important;
  text-shadow: none !important;
}
```

- [ ] **Step 4: Verify it builds**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web && npx vue-tsc --noEmit`
Expected: Success

- [ ] **Step 5: Commit**

```bash
git add src/components/BattleRound.vue
git commit -m "feat: show element icons and advantage markers in battle rounds"
```

---

### Task 11: Frontend Battle View Element Badges

**Files:**
- Modify: `web/src/views/Battle.vue`

- [ ] **Step 1: Import elements config**

Add to script imports:

```typescript
import { getElementInfo, getAdvantageType } from '../game/elements'
```

- [ ] **Step 2: Add element badge to intro cards**

In the intro phase template, after `.intro-score` for each card, add:

```html
<div class="intro-element" v-if="battleData!.my_card.element" :style="{ color: getElementInfo(battleData!.my_card.element)?.color }">
  {{ getElementInfo(battleData!.my_card.element)?.icon }} {{ getElementInfo(battleData!.my_card.element)?.name }}
</div>
```

Same for opponent card:
```html
<div class="intro-element" v-if="battleData!.opponent_card.element" :style="{ color: getElementInfo(battleData!.opponent_card.element)?.color }">
  {{ getElementInfo(battleData!.opponent_card.element)?.icon }} {{ getElementInfo(battleData!.opponent_card.element)?.name }}
</div>
```

Add between the two intro cards (after `.intro-clash`), an advantage hint:

```html
<div v-if="introAdvantage !== 'neutral'" class="intro-advantage" ref="introAdvRef">
  <span v-if="introAdvantage === 'advantage'" class="adv-text win">
    {{ getElementInfo(battleData!.my_card.element)?.icon }} → {{ getElementInfo(battleData!.opponent_card.element)?.icon }} 属性克制！
  </span>
  <span v-else class="adv-text lose">
    {{ getElementInfo(battleData!.opponent_card.element)?.icon }} → {{ getElementInfo(battleData!.my_card.element)?.icon }} 属性劣势...
  </span>
</div>
```

Add computed:
```typescript
const introAdvantage = computed(() => {
  if (!battleData.value) return 'neutral'
  return getAdvantageType(battleData.value.my_card.element, battleData.value.opponent_card.element)
})
```

- [ ] **Step 3: Add element badge to battle stage fighters**

Under each `.stage-name` in the battle stage, add:

```html
<div class="stage-element" v-if="battleData!.my_card.element" :style="{ borderColor: getElementInfo(battleData!.my_card.element)?.color + '80' }">
  {{ getElementInfo(battleData!.my_card.element)?.icon }}
</div>
```

Same for enemy card.

- [ ] **Step 4: Add styles**

```css
.intro-element {
  font-size: 13px;
  font-weight: 700;
  margin-top: 4px;
}

.intro-advantage {
  position: absolute;
  bottom: -40px;
  left: 50%;
  transform: translateX(-50%);
  white-space: nowrap;
  z-index: 2;
}

.adv-text {
  font-size: 13px;
  font-weight: 700;
  padding: 4px 12px;
  border-radius: 20px;
}

.adv-text.win {
  color: #fbbf24;
  background: rgba(251, 191, 36, 0.1);
  border: 1px solid rgba(251, 191, 36, 0.3);
}

.adv-text.lose {
  color: #6b7280;
  background: rgba(107, 114, 128, 0.1);
  border: 1px solid rgba(107, 114, 128, 0.3);
}

.stage-element {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1.5px solid;
  border-radius: 50%;
  font-size: 14px;
  background: var(--bg-deep);
}
```

- [ ] **Step 5: Verify it builds**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web && npx vue-tsc --noEmit`
Expected: Success

- [ ] **Step 6: Commit**

```bash
git add src/views/Battle.vue
git commit -m "feat: add element badges and advantage hints to battle intro and stage"
```

---

### Task 12: Update Card Service (Awaken) for Element

**Files:**
- Modify: `internal/service/card_service.go`

- [ ] **Step 1: Pass element from RecognizeResult to UserCard**

In the card awakening flow (where `RecognizeResult` is mapped to `UserCard`), ensure the `Element` field is populated:

```go
uc := &model.UserCard{
	// ...existing fields...
	Element: result.Element,
}
```

The `RecognizeResult` struct already has `Element` from Task 2. The AI prompt from Task 6 will produce it. We just need to ensure the mapping code passes it through.

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add internal/service/card_service.go
git commit -m "feat: pass element from awaken recognition to user card creation"
```

---

### Task 13: Migration Script for Existing Cards

**Files:**
- Create: `cmd/migrate_elements/main.go`

- [ ] **Step 1: Create migration script**

```go
// cmd/migrate_elements/main.go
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

	sqlite, err := store.NewSQLiteStore(cfg.Database.SQLitePath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer sqlite.Close()

	ctx := context.Background()
	nodeCfg := cfg.Engine.Nodes["generate_battle"]
	chatModel, err := engine.NewChatModelForNode(ctx, &nodeCfg)
	if err != nil {
		log.Fatalf("create chat model: %v", err)
	}

	// Get all cards without element
	cards, err := sqlite.ListUserCards("") // pass empty to get all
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
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./cmd/migrate_elements/`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add cmd/migrate_elements/main.go
git commit -m "feat: add migration script to backfill element and skill power for existing cards"
```

---

### Task 14: Integration Verification

- [ ] **Step 1: Full backend build**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith && go build ./...`
Expected: Success

- [ ] **Step 2: Full frontend type check and build**

Run: `cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web && npx vue-tsc --noEmit && npx vite build`
Expected: Both pass

- [ ] **Step 3: Commit any remaining fixes**

```bash
git add -A
git commit -m "fix: resolve any integration issues from element system"
```
