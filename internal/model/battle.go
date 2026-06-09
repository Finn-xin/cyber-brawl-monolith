package model

import "time"

type RoundReport struct {
	Round        int    `json:"round"`
	Attacker     string `json:"attacker"`
	Action       string `json:"action"`
	TrashTalk    string `json:"trash_talk"`
	Damage       int    `json:"damage"`
	Defense      string `json:"defense,omitempty"`       // Defender's defense skill (empty if not triggered)
	DefenseTalk  string `json:"defense_talk,omitempty"`  // Defender's response when defending
	FinalDamage  int    `json:"final_damage"`            // Actual damage after defense reduction
	AttackerHP       int    `json:"attacker_hp"`                    // Attacker's HP after this round
	DefenderHP       int    `json:"defender_hp"`                    // Defender's HP after this round
	SkillElement     string `json:"skill_element,omitempty"`
	ElementAdvantage string `json:"element_advantage,omitempty"`
}

type BattleRecord struct {
	ID             string        `json:"id"`
	AttackerUserID string        `json:"attacker_user_id"`
	AttackerCardID string        `json:"attacker_card_id"`
	DefenderUserID string        `json:"defender_user_id"`
	DefenderCardID string        `json:"defender_card_id"`
	Reports        []RoundReport `json:"reports"`
	WinnerCardID   string        `json:"winner_card_id"`
	ScoreChange    int           `json:"score_change"`
	EasterEgg      *EasterEgg    `json:"easter_egg,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}

// EasterEgg represents a special bond/relationship detected between two battling cards.
type EasterEgg struct {
	Type        string `json:"type"`         // "fated_rivals" | "natural_partners" | "type_advantage" | "same_origin"
	Title       string `json:"title"`        // Display title, e.g. "宿命对决！"
	Description string `json:"description"`  // Why these two are bonded
	BonusScore  int    `json:"bonus_score"`  // Extra score reward
	Effect      string `json:"effect"`       // Special battle effect description
}
