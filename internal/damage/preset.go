package damage

import (
	"math"
	"math/rand"

	"cyber-brawl-monolith/internal/element"
	"cyber-brawl-monolith/internal/model"
)

// RoundPreset holds the pre-calculated damage constraints for one round.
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

// GeneratePresets pre-calculates round presets for a battle.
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
			skill = &model.Skill{Name: "普通攻击", Power: 60, Element: attacker.Element}
		}

		// Calculate base damage with element multiplier
		mult := element.GetMultiplier(skill.Element, defender.Element)
		elemAdv := element.GetAdvantageType(skill.Element, defender.Element)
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
			Round:            i + 1,
			AttackerName:     attacker.CardName,
			SkillName:        skill.Name,
			SkillElement:     skill.Element,
			MinDamage:        minDmg,
			MaxDamage:        maxDmg,
			BaseDamage:       baseDamage,
			IsDefense:        isDefense,
			DefenseSkill:     defenseSkill,
			DefenseShield:    defenseShield,
			ElementAdvantage: elemAdv,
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
