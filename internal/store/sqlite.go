package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"

	"cyber-brawl-monolith/internal/model"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *SQLiteStore) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			nickname TEXT NOT NULL DEFAULT '',
			avatar_url TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS cards (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			skill_file TEXT NOT NULL DEFAULT '',
			base_hp INTEGER NOT NULL DEFAULT 100,
			is_preset INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS user_cards (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			card_id TEXT NOT NULL DEFAULT '',
			card_name TEXT NOT NULL,
			persona TEXT NOT NULL DEFAULT '',
			skills_json TEXT NOT NULL DEFAULT '[]',
			defense_skills_json TEXT NOT NULL DEFAULT '[]',
			trash_talk_style TEXT NOT NULL DEFAULT '',
			image_url TEXT NOT NULL DEFAULT '',
			score INTEGER NOT NULL DEFAULT 1000,
			awakened_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS battle_records (
			id TEXT PRIMARY KEY,
			attacker_user_id TEXT NOT NULL,
			attacker_card_id TEXT NOT NULL,
			defender_user_id TEXT NOT NULL,
			defender_card_id TEXT NOT NULL,
			reports_json TEXT NOT NULL,
			winner_card_id TEXT NOT NULL,
			score_change INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}

	// Migration: add defense_skills_json column if not exists (for existing databases)
	s.db.Exec(`ALTER TABLE user_cards ADD COLUMN defense_skills_json TEXT NOT NULL DEFAULT '[]'`)
	// Migration: add easter_egg_json column to battle_records
	s.db.Exec(`ALTER TABLE battle_records ADD COLUMN easter_egg_json TEXT NOT NULL DEFAULT 'null'`)
	// Migration: add element column to user_cards
	s.db.Exec(`ALTER TABLE user_cards ADD COLUMN element TEXT NOT NULL DEFAULT ''`)

	return nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// --- User ---

func (s *SQLiteStore) EnsureUser(userID string) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO users (id, created_at) VALUES (?, ?)`,
		userID, time.Now(),
	)
	return err
}

// --- Card ---

func (s *SQLiteStore) GetCard(cardID string) (*model.Card, error) {
	row := s.db.QueryRow(`SELECT id, name, skill_file, base_hp, is_preset FROM cards WHERE id = ?`, cardID)
	var c model.Card
	var isPreset int
	if err := row.Scan(&c.ID, &c.Name, &c.SkillFile, &c.BaseHP, &isPreset); err != nil {
		return nil, err
	}
	c.IsPreset = isPreset == 1
	return &c, nil
}

func (s *SQLiteStore) UpsertCard(c *model.Card) error {
	isPreset := 0
	if c.IsPreset {
		isPreset = 1
	}
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO cards (id, name, skill_file, base_hp, is_preset) VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.SkillFile, c.BaseHP, isPreset,
	)
	return err
}

// --- UserCard ---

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

func (s *SQLiteStore) GetUserCard(id string) (*model.UserCard, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at
		 FROM user_cards WHERE id = ?`, id,
	)
	return scanUserCard(row)
}

func (s *SQLiteStore) ListUserCards(userID string) ([]*model.UserCard, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at
		 FROM user_cards WHERE user_id = ? ORDER BY awakened_at DESC`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*model.UserCard
	for rows.Next() {
		uc, err := scanUserCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, uc)
	}
	return cards, nil
}

func (s *SQLiteStore) ListAllUserCards() ([]*model.UserCard, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at
		 FROM user_cards ORDER BY awakened_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*model.UserCard
	for rows.Next() {
		uc, err := scanUserCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, uc)
	}
	return cards, nil
}

func (s *SQLiteStore) UpdateUserCardScore(id string, delta int) error {
	_, err := s.db.Exec(
		`UPDATE user_cards SET score = MAX(0, score + ?) WHERE id = ?`, delta, id,
	)
	return err
}

func (s *SQLiteStore) UpdateUserCardElement(id string, element string, skillsJSON string, defenseSkillsJSON string) error {
	_, err := s.db.Exec(
		`UPDATE user_cards SET element = ?, skills_json = ?, defense_skills_json = ? WHERE id = ?`,
		element, skillsJSON, defenseSkillsJSON, id,
	)
	return err
}

func (s *SQLiteStore) GetRandomUserCard(excludeUserID string) (*model.UserCard, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, defense_skills_json, trash_talk_style, image_url, score, element, awakened_at
		 FROM user_cards WHERE user_id != ? ORDER BY RANDOM() LIMIT 1`, excludeUserID,
	)
	return scanUserCard(row)
}

type scanner interface {
	Scan(dest ...any) error
}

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

// --- BattleRecord ---

func (s *SQLiteStore) CreateBattleRecord(br *model.BattleRecord) error {
	if br.ID == "" {
		br.ID = "b_" + uuid.New().String()[:8]
	}
	reportsJSON, _ := json.Marshal(br.Reports)
	easterEggJSON := "null"
	if br.EasterEgg != nil {
		b, _ := json.Marshal(br.EasterEgg)
		easterEggJSON = string(b)
	}
	_, err := s.db.Exec(
		`INSERT INTO battle_records (id, attacker_user_id, attacker_card_id, defender_user_id, defender_card_id, reports_json, winner_card_id, score_change, easter_egg_json, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		br.ID, br.AttackerUserID, br.AttackerCardID,
		br.DefenderUserID, br.DefenderCardID,
		string(reportsJSON), br.WinnerCardID, br.ScoreChange, easterEggJSON, time.Now(),
	)
	return err
}

// CardBattleStats holds win/loss stats for a specific card.
type CardBattleStats struct {
	Total   int
	Wins    int
	Losses  int
	WinRate int
}

func (s *SQLiteStore) GetCardBattleStats(cardID string) CardBattleStats {
	var stats CardBattleStats
	row := s.db.QueryRow(
		`SELECT COUNT(*) FROM battle_records WHERE attacker_card_id = ? OR defender_card_id = ?`,
		cardID, cardID,
	)
	row.Scan(&stats.Total)

	row = s.db.QueryRow(
		`SELECT COUNT(*) FROM battle_records WHERE winner_card_id = ?`, cardID,
	)
	row.Scan(&stats.Wins)

	stats.Losses = stats.Total - stats.Wins
	if stats.Total > 0 {
		stats.WinRate = stats.Wins * 100 / stats.Total
	}
	return stats
}

func (s *SQLiteStore) ListBattleRecords(userID string, page, size int) ([]*model.BattleRecord, error) {
	offset := (page - 1) * size
	rows, err := s.db.Query(
		`SELECT id, attacker_user_id, attacker_card_id, defender_user_id, defender_card_id, reports_json, winner_card_id, score_change, COALESCE(easter_egg_json, 'null'), created_at
		 FROM battle_records WHERE attacker_user_id = ? OR defender_user_id = ?
		 ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		userID, userID, size, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*model.BattleRecord
	for rows.Next() {
		var br model.BattleRecord
		var reportsJSON, easterEggJSON string
		if err := rows.Scan(
			&br.ID, &br.AttackerUserID, &br.AttackerCardID,
			&br.DefenderUserID, &br.DefenderCardID,
			&reportsJSON, &br.WinnerCardID, &br.ScoreChange, &easterEggJSON, &br.CreatedAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(reportsJSON), &br.Reports)
		if easterEggJSON != "null" && easterEggJSON != "" {
			var egg model.EasterEgg
			if json.Unmarshal([]byte(easterEggJSON), &egg) == nil {
				br.EasterEgg = &egg
			}
		}
		records = append(records, &br)
	}
	return records, nil
}
