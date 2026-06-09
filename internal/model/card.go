package model

import "time"

type Card struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SkillFile string `json:"skill_file"`
	BaseHP    int    `json:"base_hp"`
	IsPreset  bool   `json:"is_preset"`
}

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
