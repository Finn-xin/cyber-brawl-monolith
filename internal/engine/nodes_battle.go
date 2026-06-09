package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/damage"
	"cyber-brawl-monolith/internal/element"
	"cyber-brawl-monolith/internal/model"
)

// BattleInput is the input to the battle graph.
type BattleInput struct {
	CardA      *model.UserCard
	CardB      *model.UserCard
	PromptPath string
	Presets    []damage.RoundPreset
}

// BattleOutput is the output from the battle graph.
type BattleOutput struct {
	Reports      []model.RoundReport
	WinnerCardID string
	EasterEgg    *model.EasterEgg
}

// BuildBattlePromptMessages constructs messages for the battle generation.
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

// BattleResponseJSON is the new structured battle response format.
type BattleResponseJSON struct {
	EasterEgg *model.EasterEgg  `json:"easter_egg"`
	Reports   []model.RoundReport `json:"reports"`
}

// ParseBattleResponse parses the LLM response into round reports and optional easter egg.
func ParseBattleResponse(content string) ([]model.RoundReport, *model.EasterEgg, error) {
	cleaned := strings.TrimSpace(content)

	// Strip markdown code block if present
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		start, end := 1, len(lines)-1
		if end > start {
			cleaned = strings.Join(lines[start:end], "\n")
		}
	}

	// Try parsing as new structured format (object with easter_egg + reports)
	var structured BattleResponseJSON
	if err := json.Unmarshal([]byte(cleaned), &structured); err == nil {
		if len(structured.Reports) > 0 {
			return structured.Reports, structured.EasterEgg, nil
		}
	}

	// Fallback: extract JSON object with regex
	reObj := regexp.MustCompile(`\{[\s\S]*\}`)
	matchObj := reObj.FindString(cleaned)
	if matchObj != "" {
		if err := json.Unmarshal([]byte(matchObj), &structured); err == nil && len(structured.Reports) > 0 {
			return structured.Reports, structured.EasterEgg, nil
		}
	}

	// Legacy fallback: try parsing as plain array (old format)
	var reports []model.RoundReport
	if err := json.Unmarshal([]byte(cleaned), &reports); err == nil {
		if len(reports) > 0 {
			return reports, nil, nil
		}
	}

	re := regexp.MustCompile(`\[[\s\S]*\]`)
	match := re.FindString(cleaned)
	if match != "" {
		if err := json.Unmarshal([]byte(match), &reports); err == nil && len(reports) > 0 {
			return reports, nil, nil
		}
	}

	maxLen := len(content)
	if maxLen > 300 {
		maxLen = 300
	}
	return nil, nil, fmt.Errorf("failed to parse battle response: %s", content[:maxLen])
}

// DetermineWinner finds who won by looking at the last round's HP values.
// The AI is instructed to end the battle when someone's HP reaches 0.
// This function validates and returns the winner's card ID.
func DetermineWinner(reports []model.RoundReport, cardA, cardB *model.UserCard, baseHP int) string {
	if len(reports) == 0 {
		return cardA.ID
	}

	lastRound := reports[len(reports)-1]

	// The defender in the last round whose HP is 0 is the loser
	if lastRound.DefenderHP <= 0 {
		// The attacker of the last round wins
		if lastRound.Attacker == cardA.CardName {
			return cardA.ID
		}
		return cardB.ID
	}

	// If AI didn't properly end with HP=0, calculate manually
	hpA := baseHP
	hpB := baseHP
	for _, r := range reports {
		dmg := r.FinalDamage
		if dmg == 0 {
			dmg = r.Damage // fallback if FinalDamage not set
		}
		if r.Attacker == cardA.CardName {
			hpB -= dmg
		} else {
			hpA -= dmg
		}
	}

	if hpB <= 0 {
		return cardA.ID
	}
	if hpA <= 0 {
		return cardB.ID
	}

	// Neither reached 0 — whoever has lower HP loses
	if hpA > hpB {
		return cardA.ID
	}
	return cardB.ID
}

// ValidateAndTrimReports ensures the battle ends when HP reaches 0,
// trimming any rounds after a character dies.
func ValidateAndTrimReports(reports []model.RoundReport, cardAName string, baseHP int) []model.RoundReport {
	hpA := baseHP
	hpB := baseHP

	for i, r := range reports {
		dmg := r.FinalDamage
		if dmg == 0 {
			dmg = r.Damage
		}
		if r.Attacker == cardAName {
			hpB -= dmg
			if hpB <= 0 {
				// Fix final damage so HP is exactly 0
				reports[i].FinalDamage = dmg + hpB // reduce by overshoot
				reports[i].DefenderHP = 0
				return reports[:i+1]
			}
		} else {
			hpA -= dmg
			if hpA <= 0 {
				reports[i].FinalDamage = dmg + hpA
				reports[i].DefenderHP = 0
				return reports[:i+1]
			}
		}
	}
	return reports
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

// validateDamageAgainstPresets clamps AI damage values to preset ranges.
func validateDamageAgainstPresets(reports []model.RoundReport, presets []damage.RoundPreset) []model.RoundReport {
	for i := range reports {
		if i >= len(presets) {
			break
		}
		p := presets[i]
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
		reports[i].ElementAdvantage = presets[i].ElementAdvantage
	}
}
