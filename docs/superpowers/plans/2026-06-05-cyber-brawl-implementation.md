# Cyber Brawl MVP 1.0 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a complete AI-powered card battle platform with Go backend (Eino Graph Pipeline) and Vue 3 H5 frontend.

**Architecture:** Go monolith using cloudwego/eino for AI orchestration with per-node model configuration. SQLite for persistence, Redis for match queues. Vue 3 + Vant 4 H5 frontend with battle animation playback.

**Tech Stack:** Go 1.26, cloudwego/eino v0.9.4, eino-ext (OpenAI ChatModel), SQLite, Redis, gorilla/websocket, Vue 3, Vite, TypeScript, Vant 4

---

## File Map

### Backend

| File | Responsibility |
|------|---------------|
| `cmd/server/main.go` | Application entry point, wire dependencies, start server |
| `internal/config/config.go` | YAML config loading, struct definitions for all settings |
| `internal/model/card.go` | Card, UserCard struct definitions |
| `internal/model/user.go` | User struct definition |
| `internal/model/battle.go` | BattleRecord, RoundReport struct definitions |
| `internal/store/sqlite.go` | SQLite connection, schema migration, all CRUD operations |
| `internal/store/redis.go` | Redis connection, match queue ZSet operations |
| `internal/service/card_service.go` | Card awaken logic (calls AI engine, persists results) |
| `internal/service/match_service.go` | Match queue join/find/remove operations |
| `internal/service/battle_service.go` | Battle orchestration (match + AI battle + score update) |
| `internal/engine/llm_factory.go` | Per-node ChatModel instance creation |
| `internal/engine/graph_awaken.go` | Awaken Graph definition and compilation |
| `internal/engine/nodes_awaken.go` | RecognizeCard and MergePersona node implementations |
| `internal/engine/graph_battle.go` | Battle Graph definition and compilation |
| `internal/engine/nodes_battle.go` | LoadSkills, BuildPrompt, GenerateBattle, ParseResult nodes |
| `internal/server/router.go` | HTTP router setup, static file serving, CORS |
| `internal/server/handler_card.go` | POST /api/v1/card/awaken, GET /api/v1/card/list |
| `internal/server/handler_battle.go` | POST /api/v1/battle/match, GET /api/v1/battle/history |
| `internal/server/websocket.go` | WebSocket hub, connection management, event push |
| `config.yaml` | Runtime configuration file |
| `assets/core_prompts/battle_engine.md` | Battle judge system prompt |
| `assets/core_prompts/card_recognize.md` | Card recognition system prompt |
| `assets/card_skills/1001_linchong.md` | Preset: Lin Chong |
| `assets/card_skills/1002_lujunyi.md` | Preset: Lu Junyi |

### Frontend

| File | Responsibility |
|------|---------------|
| `web/package.json` | Dependencies and scripts |
| `web/vite.config.ts` | Vite config with API proxy |
| `web/tsconfig.json` | TypeScript config |
| `web/index.html` | HTML entry with viewport meta |
| `web/src/main.ts` | Vue app bootstrap |
| `web/src/App.vue` | Root component with router-view |
| `web/src/router/index.ts` | Vue Router routes |
| `web/src/api/index.ts` | Axios API client |
| `web/src/composables/useWebSocket.ts` | WebSocket composable |
| `web/src/views/Home.vue` | Card list page |
| `web/src/views/Awaken.vue` | Photo upload + recognition result |
| `web/src/views/Battle.vue` | Battle animation playback |
| `web/src/views/History.vue` | Battle history list |
| `web/src/components/CardItem.vue` | Card display component |
| `web/src/components/BattleRound.vue` | Single round display |
| `web/src/components/HpBar.vue` | HP bar with animation |

---

## Task 1: Project Scaffolding & Configuration

**Files:**
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Create: `config.yaml`
- Modify: `go.mod`

- [ ] **Step 1: Initialize go.mod with required dependencies**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
go mod edit -go=1.22
go get github.com/cloudwego/eino@latest
go get github.com/cloudwego/eino-ext/components/model/openai@latest
go get github.com/gorilla/websocket@latest
go get github.com/mattn/go-sqlite3@latest
go get github.com/redis/go-redis/v9@latest
go get gopkg.in/yaml.v3@latest
go get github.com/google/uuid@latest
```

- [ ] **Step 2: Create config.yaml**

Create `config.yaml`:

```yaml
server:
  port: 8080
  mode: debug
  upload_dir: ./uploads

engine:
  prompts_dir: ./assets/core_prompts
  skills_dir: ./assets/card_skills
  retry_count: 2
  nodes:
    recognize_card:
      provider: qwen
      model: qwen-vl-plus
      base_url: https://dashscope.aliyuncs.com/compatible-mode/v1
      api_key: ${QWEN_VL_API_KEY}
      max_tokens: 512
      temperature: 0.3
    generate_battle:
      provider: deepseek
      model: deepseek-chat
      base_url: https://api.deepseek.com/v1
      api_key: ${DEEPSEEK_API_KEY}
      max_tokens: 1024
      temperature: 0.8
    parse_result:
      provider: deepseek
      model: deepseek-chat
      base_url: https://api.deepseek.com/v1
      api_key: ${DEEPSEEK_API_KEY}
      max_tokens: 256
      temperature: 0.1

storage:
  sqlite_path: ./data/cyber_brawl.db
  redis_addr: localhost:6379
  redis_password: ""
  redis_db: 0

battle:
  total_rounds: 3
  base_hp: 100
  match_score_range: 100
  win_score: 15
  lose_score: 10
```

- [ ] **Step 3: Create config.go**

Create `internal/config/config.go`:

```go
package config

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Engine  EngineConfig  `yaml:"engine"`
	Storage StorageConfig `yaml:"storage"`
	Battle  BattleConfig  `yaml:"battle"`
}

type ServerConfig struct {
	Port      int    `yaml:"port"`
	Mode      string `yaml:"mode"`
	UploadDir string `yaml:"upload_dir"`
}

type EngineConfig struct {
	PromptsDir string                   `yaml:"prompts_dir"`
	SkillsDir  string                   `yaml:"skills_dir"`
	RetryCount int                      `yaml:"retry_count"`
	Nodes      map[string]NodeModelConfig `yaml:"nodes"`
}

type NodeModelConfig struct {
	Provider    string  `yaml:"provider"`
	Model       string  `yaml:"model"`
	BaseURL     string  `yaml:"base_url"`
	APIKey      string  `yaml:"api_key"`
	MaxTokens   int     `yaml:"max_tokens"`
	Temperature float32 `yaml:"temperature"`
}

type StorageConfig struct {
	SQLitePath    string `yaml:"sqlite_path"`
	RedisAddr     string `yaml:"redis_addr"`
	RedisPassword string `yaml:"redis_password"`
	RedisDB       int    `yaml:"redis_db"`
}

type BattleConfig struct {
	TotalRounds     int `yaml:"total_rounds"`
	BaseHP          int `yaml:"base_hp"`
	MatchScoreRange int `yaml:"match_score_range"`
	WinScore        int `yaml:"win_score"`
	LoseScore       int `yaml:"lose_score"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Expand environment variables in the YAML
	expanded := os.ExpandEnv(string(data))
	// Also handle ${VAR} that didn't resolve — leave them empty
	expanded = expandUnresolved(expanded)

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func expandUnresolved(s string) string {
	// Replace any remaining ${...} patterns with empty string
	result := s
	for {
		start := strings.Index(result, "${")
		if start == -1 {
			break
		}
		end := strings.Index(result[start:], "}")
		if end == -1 {
			break
		}
		result = result[:start] + result[start+end+1:]
	}
	return result
}
```

- [ ] **Step 4: Create main.go stub**

Create `cmd/server/main.go`:

```go
package main

import (
	"log"

	"cyber-brawl-monolith/internal/config"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Printf("Cyber Brawl server starting on port %d...", cfg.Server.Port)
}
```

- [ ] **Step 5: Verify compilation**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
go mod tidy
go build ./cmd/server/
```

Expected: Build succeeds with no errors.

- [ ] **Step 6: Commit**

```bash
git init
git add go.mod go.sum cmd/ internal/config/ config.yaml
git commit -m "feat: project scaffolding with config loading"
```

---

## Task 2: Data Models

**Files:**
- Create: `internal/model/user.go`
- Create: `internal/model/card.go`
- Create: `internal/model/battle.go`

- [ ] **Step 1: Create user.go**

Create `internal/model/user.go`:

```go
package model

import "time"

type User struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}
```

- [ ] **Step 2: Create card.go**

Create `internal/model/card.go`:

```go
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
}

type UserCard struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	CardID         string    `json:"card_id"`
	CardName       string    `json:"card_name"`
	Persona        string    `json:"persona"`
	Skills         []Skill   `json:"skills"`
	TrashTalkStyle string    `json:"trash_talk_style"`
	ImageURL       string    `json:"image_url"`
	Score          int       `json:"score"`
	AwakenedAt     time.Time `json:"awakened_at"`
}

// RecognizeResult is the structured output from the multimodal recognition node.
type RecognizeResult struct {
	CardName        string   `json:"card_name"`
	CardIdentity    string   `json:"card_identity"`
	Persona         string   `json:"persona"`
	Skills          []Skill  `json:"skills"`
	TrashTalkStyle  string   `json:"trash_talk_style"`
	SampleTrashTalk []string `json:"sample_trash_talks"`
}
```

- [ ] **Step 3: Create battle.go**

Create `internal/model/battle.go`:

```go
package model

import "time"

type RoundReport struct {
	Round     int    `json:"round"`
	Attacker  string `json:"attacker"`
	Action    string `json:"action"`
	TrashTalk string `json:"trash_talk"`
	Damage    int    `json:"damage"`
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
	CreatedAt      time.Time     `json:"created_at"`
}
```

- [ ] **Step 4: Verify compilation**

```bash
go build ./internal/model/
```

Expected: Build succeeds.

- [ ] **Step 5: Commit**

```bash
git add internal/model/
git commit -m "feat: add data model definitions"
```

---

## Task 3: SQLite Store

**Files:**
- Create: `internal/store/sqlite.go`

- [ ] **Step 1: Create sqlite.go**

Create `internal/store/sqlite.go`:

```go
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
	_, err := s.db.Exec(
		`INSERT INTO user_cards (id, user_id, card_id, card_name, persona, skills_json, trash_talk_style, image_url, score, awakened_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uc.ID, uc.UserID, uc.CardID, uc.CardName, uc.Persona,
		string(skillsJSON), uc.TrashTalkStyle, uc.ImageURL, uc.Score, time.Now(),
	)
	return err
}

func (s *SQLiteStore) GetUserCard(id string) (*model.UserCard, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, trash_talk_style, image_url, score, awakened_at
		 FROM user_cards WHERE id = ?`, id,
	)
	return scanUserCard(row)
}

func (s *SQLiteStore) ListUserCards(userID string) ([]*model.UserCard, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, trash_talk_style, image_url, score, awakened_at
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

func (s *SQLiteStore) UpdateUserCardScore(id string, delta int) error {
	_, err := s.db.Exec(
		`UPDATE user_cards SET score = MAX(0, score + ?) WHERE id = ?`, delta, id,
	)
	return err
}

func (s *SQLiteStore) GetRandomUserCard(excludeUserID string) (*model.UserCard, error) {
	row := s.db.QueryRow(
		`SELECT id, user_id, card_id, card_name, persona, skills_json, trash_talk_style, image_url, score, awakened_at
		 FROM user_cards WHERE user_id != ? ORDER BY RANDOM() LIMIT 1`, excludeUserID,
	)
	return scanUserCard(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUserCard(s scanner) (*model.UserCard, error) {
	var uc model.UserCard
	var skillsJSON string
	if err := s.Scan(
		&uc.ID, &uc.UserID, &uc.CardID, &uc.CardName,
		&uc.Persona, &skillsJSON, &uc.TrashTalkStyle,
		&uc.ImageURL, &uc.Score, &uc.AwakenedAt,
	); err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(skillsJSON), &uc.Skills)
	return &uc, nil
}

// --- BattleRecord ---

func (s *SQLiteStore) CreateBattleRecord(br *model.BattleRecord) error {
	if br.ID == "" {
		br.ID = "b_" + uuid.New().String()[:8]
	}
	reportsJSON, _ := json.Marshal(br.Reports)
	_, err := s.db.Exec(
		`INSERT INTO battle_records (id, attacker_user_id, attacker_card_id, defender_user_id, defender_card_id, reports_json, winner_card_id, score_change, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		br.ID, br.AttackerUserID, br.AttackerCardID,
		br.DefenderUserID, br.DefenderCardID,
		string(reportsJSON), br.WinnerCardID, br.ScoreChange, time.Now(),
	)
	return err
}

func (s *SQLiteStore) ListBattleRecords(userID string, page, size int) ([]*model.BattleRecord, error) {
	offset := (page - 1) * size
	rows, err := s.db.Query(
		`SELECT id, attacker_user_id, attacker_card_id, defender_user_id, defender_card_id, reports_json, winner_card_id, score_change, created_at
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
		var reportsJSON string
		if err := rows.Scan(
			&br.ID, &br.AttackerUserID, &br.AttackerCardID,
			&br.DefenderUserID, &br.DefenderCardID,
			&reportsJSON, &br.WinnerCardID, &br.ScoreChange, &br.CreatedAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(reportsJSON), &br.Reports)
		records = append(records, &br)
	}
	return records, nil
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./internal/store/
```

Expected: Build succeeds.

- [ ] **Step 3: Commit**

```bash
git add internal/store/sqlite.go
git commit -m "feat: SQLite store with schema migration and CRUD"
```

---

## Task 4: Redis Match Queue

**Files:**
- Create: `internal/store/redis.go`

- [ ] **Step 1: Create redis.go**

Create `internal/store/redis.go`:

```go
package store

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/redis/go-redis/v9"
)

const matchQueueKey = "match:queue"

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return &RedisStore{client: client}, nil
}

func (r *RedisStore) Close() error {
	return r.client.Close()
}

// JoinQueue adds a user card to the match queue with their score.
func (r *RedisStore) JoinQueue(ctx context.Context, userID, userCardID string, score int) error {
	member := fmt.Sprintf("%s:%s", userID, userCardID)
	return r.client.ZAdd(ctx, matchQueueKey, redis.Z{
		Score:  float64(score),
		Member: member,
	}).Err()
}

// LeaveQueue removes a user card from the match queue.
func (r *RedisStore) LeaveQueue(ctx context.Context, userID, userCardID string) error {
	member := fmt.Sprintf("%s:%s", userID, userCardID)
	return r.client.ZRem(ctx, matchQueueKey, member).Err()
}

// FindOpponent finds a random opponent within the score range, excluding the given user.
func (r *RedisStore) FindOpponent(ctx context.Context, userID string, score int, scoreRange int) (opponentUserID, opponentCardID string, found bool, err error) {
	minScore := float64(score - scoreRange)
	maxScore := float64(score + scoreRange)

	members, err := r.client.ZRangeByScore(ctx, matchQueueKey, &redis.ZRangeBy{
		Min: fmt.Sprintf("%f", minScore),
		Max: fmt.Sprintf("%f", maxScore),
	}).Result()
	if err != nil {
		return "", "", false, err
	}

	// Filter out the user's own entries
	var candidates []string
	for _, m := range members {
		uid, _ := parseMember(m)
		if uid != userID {
			candidates = append(candidates, m)
		}
	}

	if len(candidates) == 0 {
		return "", "", false, nil
	}

	// Random pick
	chosen := candidates[rand.Intn(len(candidates))]
	uid, ucid := parseMember(chosen)
	return uid, ucid, true, nil
}

func parseMember(m string) (userID, userCardID string) {
	for i := len(m) - 1; i >= 0; i-- {
		if m[i] == ':' {
			return m[:i], m[i+1:]
		}
	}
	return m, ""
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./internal/store/
```

Expected: Build succeeds.

- [ ] **Step 3: Commit**

```bash
git add internal/store/redis.go
git commit -m "feat: Redis match queue with ZSet operations"
```

---

## Task 5: Prompt Assets

**Files:**
- Create: `assets/core_prompts/battle_engine.md`
- Create: `assets/core_prompts/card_recognize.md`
- Create: `assets/card_skills/1001_linchong.md`
- Create: `assets/card_skills/1002_lujunyi.md`

- [ ] **Step 1: Create battle_engine.md**

Create `assets/core_prompts/battle_engine.md`:

```markdown
你是一个卡牌乱斗文字生成器。现在有两张实体卡牌在虚拟江湖中进行对决。
请根据输入的卡牌A人设和卡牌B人设，模拟它们之间激烈的交锋。

【对决核心规则】
1. 比赛一共进行 3 个回合。
2. 每一回合，攻击方必须使出符合其原著人设的经典招式，并说出一句极具性格特色、网感爆棚、甚至带有歇后语或讽刺意味的"烫嘴垃圾话"。
3. 防守方会受到伤害并扣减血量。
4. 攻击方交替进行：第1回合卡牌A攻击，第2回合卡牌B攻击，第3回合卡牌A攻击。
5. damage 值在 20-45 之间随机波动，体现招式威力差异。

【必须严格按以下 JSON 数组格式输出，不要包含任何多余的解释、Markdown 代码块标记或 Prose 文本】：
[
  {"round": 1, "attacker": "卡牌A名称", "action": "使出招式名称", "trash_talk": "垃圾话内容", "damage": 25},
  {"round": 2, "attacker": "卡牌B名称", "action": "使出招式名称", "trash_talk": "垃圾话内容", "damage": 30},
  {"round": 3, "attacker": "卡牌A名称", "action": "致命一击招式", "trash_talk": "垃圾话内容", "damage": 45}
]
```

- [ ] **Step 2: Create card_recognize.md**

Create `assets/core_prompts/card_recognize.md`:

```markdown
你是一个卡牌/手办/盲盒识别专家和角色设定师。

用户会上传一张实体卡牌、手办或盲盒的照片。请完成以下任务：

1. 识别照片中的角色/IP 身份
2. 基于识别结果，生成一份完整的"赛博乱斗"战斗人设

【输出要求】严格按以下 JSON 格式输出，不要包含任何多余解释：
{
  "card_name": "角色名称",
  "card_identity": "角色出处和身份简介（一句话）",
  "persona": "性格特征描述（50字内）",
  "skills": [
    {"name": "招式名称", "description": "招式描述（20字内）"},
    {"name": "招式名称", "description": "招式描述（20字内）"},
    {"name": "招式名称", "description": "招式描述（20字内）"}
  ],
  "trash_talk_style": "垃圾话风格描述（20字内）",
  "sample_trash_talks": ["示例垃圾话1", "示例垃圾话2"]
}
```

- [ ] **Step 3: Create 1001_linchong.md**

Create `assets/card_skills/1001_linchong.md`:

```markdown
# 卡牌ID: 1001
# 卡牌名称: 豹子头林冲

【基础背景】
原东京八十万禁军教头，生性隐忍、武艺高强，一旦被逼入绝境则会爆发惊人的杀伤力。

【战斗招式】
- 林家枪法：虚晃一枪，直取要害。
- 风雪山神庙之怒：寒芒先到，随后枪出如龙，带着漫天风雪。
- 丈八蛇矛横扫：大范围物理重击。

【性格与垃圾话风格】
平时说话客气低调，甚至带有一丝公务员的刻板；但在战斗中出手极狠，喜欢用冷静、杀人诛心的职场黑话进行反向嘲讽（例如："你这个KPI我看是完不成了"、"请阁下注意你对我说话的底层逻辑"）。
```

- [ ] **Step 4: Create 1002_lujunyi.md**

Create `assets/card_skills/1002_lujunyi.md`:

```markdown
# 卡牌ID: 1002
# 卡牌名称: 玉麒麟卢俊义

【基础背景】
北京城第一等长者，河北三绝之首，棍棒天下无双。原为富商员外，后被骗上梁山。

【战斗招式】
- 麒麟黄金矛：以金矛横扫千军，力道极大。
- 玉麒麟连环枪：快如闪电的连续刺击。
- 天罡北斗阵踏：借阵法之力的重踏碎地攻击。

【性格与垃圾话风格】
说话文雅中带着富人的倨傲，喜欢用"投资""回报率""身价"等商业术语来嘲讽对手（例如："你这身价，连我府上马桶的投资回报率都比不上"、"就这实力还想和我谈对赌协议？"）。
```

- [ ] **Step 5: Commit**

```bash
git add assets/
git commit -m "feat: add prompt templates and preset card skills"
```

---

## Task 6: LLM Factory

**Files:**
- Create: `internal/engine/llm_factory.go`

- [ ] **Step 1: Create llm_factory.go**

Create `internal/engine/llm_factory.go`:

```go
package engine

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"

	"cyber-brawl-monolith/internal/config"
)

// NewChatModelForNode creates an independent ChatModel instance for a specific graph node.
// All providers (DeepSeek, Qwen, Zhipu, OpenAI) use OpenAI-compatible API format.
func NewChatModelForNode(ctx context.Context, cfg *config.NodeModelConfig) (model.ChatModel, error) {
	temp := cfg.Temperature
	maxTokens := cfg.MaxTokens
	return openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:       cfg.Model,
		APIKey:      cfg.APIKey,
		BaseURL:     cfg.BaseURL,
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	})
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./internal/engine/
```

Expected: Build succeeds.

- [ ] **Step 3: Commit**

```bash
git add internal/engine/llm_factory.go
git commit -m "feat: LLM factory with per-node model configuration"
```

---

## Task 7: Awaken Graph (Multimodal Recognition)

**Files:**
- Create: `internal/engine/nodes_awaken.go`
- Create: `internal/engine/graph_awaken.go`

- [ ] **Step 1: Create nodes_awaken.go**

Create `internal/engine/nodes_awaken.go`:

```go
package engine

import (
	"context"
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
	ImageBase64 string // base64-encoded image data
	MIMEType    string // e.g. "image/jpeg"
	SkillsDir   string // path to assets/card_skills/
	PromptPath  string // path to card_recognize.md
}

// AwakenOutput is the output from the awaken graph.
type AwakenOutput struct {
	RecognizeResult *model.RecognizeResult
	PresetSkillFile string // non-empty if a preset was found
}

// BuildRecognizeMessages constructs the multimodal messages for the recognition node.
func BuildRecognizeMessages(input *AwakenInput) ([]*schema.Message, error) {
	promptContent, err := os.ReadFile(input.PromptPath)
	if err != nil {
		return nil, fmt.Errorf("read recognize prompt: %w", err)
	}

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
					Type: schema.ChatMessagePartTypeText,
					Text: "请识别这张卡牌并生成战斗人设。",
				},
				{
					Type: schema.ChatMessagePartTypeImageURL,
					ImageURL: &schema.ChatMessageImageURL{
						URL:    imageDataURL,
						Detail: schema.ImageURLDetailAuto,
					},
				},
			},
		},
	}
	return messages, nil
}

// ParseRecognizeResponse parses the LLM response into a RecognizeResult.
func ParseRecognizeResponse(content string) (*model.RecognizeResult, error) {
	// Try direct parse first
	var result model.RecognizeResult
	cleaned := strings.TrimSpace(content)
	// Strip markdown code block if present
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		start, end := 1, len(lines)-1
		if end > start {
			cleaned = strings.Join(lines[start:end], "\n")
		}
	}
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return nil, fmt.Errorf("parse recognize response: %w (raw: %s)", err, content[:min(len(content), 200)])
	}
	return &result, nil
}

// MergePersona checks for preset skill files and merges with AI-generated result.
func MergePersona(skillsDir string, result *model.RecognizeResult) (presetFile string) {
	// Scan skill files for matching card name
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

- [ ] **Step 2: Create graph_awaken.go**

Create `internal/engine/graph_awaken.go`:

```go
package engine

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/config"
	internalModel "cyber-brawl-monolith/internal/model"
)

// AwakenEngine handles card recognition via multimodal AI.
type AwakenEngine struct {
	chatModel  model.ChatModel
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

// Recognize runs the multimodal recognition pipeline.
func (e *AwakenEngine) Recognize(ctx context.Context, imageBase64, mimeType string) (*AwakenOutput, error) {
	input := &AwakenInput{
		ImageBase64: imageBase64,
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

// BuildAwakenGraph creates a compiled Eino Graph for the awaken pipeline.
// This demonstrates the Graph API usage — for MVP, the simpler Recognize() method above is used.
func BuildAwakenGraph(ctx context.Context, chatModel model.ChatModel, promptPath, skillsDir string) (compose.Runnable[*AwakenInput, *AwakenOutput], error) {
	graph := compose.NewGraph[*AwakenInput, *AwakenOutput]()

	// Node 1: Build messages and call LLM
	recognizeFn := compose.InvokableLambda(func(ctx context.Context, input *AwakenInput) (*schema.Message, error) {
		messages, err := BuildRecognizeMessages(input)
		if err != nil {
			return nil, err
		}
		return chatModel.Generate(ctx, messages)
	})

	// Node 2: Parse and merge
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

// Ensure AwakenEngine uses the Eino graph internally
type awakenGraphEngine struct {
	runnable compose.Runnable[*AwakenInput, *AwakenOutput]
}
```

- [ ] **Step 3: Verify compilation**

```bash
go build ./internal/engine/
```

Expected: Build succeeds. (May have unused variable warnings for `awakenGraphEngine` — that's fine, it's a type definition for future use.)

- [ ] **Step 4: Commit**

```bash
git add internal/engine/nodes_awaken.go internal/engine/graph_awaken.go
git commit -m "feat: awaken engine with multimodal recognition graph"
```

---

## Task 8: Battle Graph

**Files:**
- Create: `internal/engine/nodes_battle.go`
- Create: `internal/engine/graph_battle.go`

- [ ] **Step 1: Create nodes_battle.go**

Create `internal/engine/nodes_battle.go`:

```go
package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/model"
)

// BattleInput is the input to the battle graph.
type BattleInput struct {
	CardA      *model.UserCard
	CardB      *model.UserCard
	PromptPath string // path to battle_engine.md
}

// BattleOutput is the output from the battle graph.
type BattleOutput struct {
	Reports      []model.RoundReport
	WinnerCardID string
}

// BuildBattlePromptMessages constructs the messages for the battle generation node.
func BuildBattlePromptMessages(input *BattleInput) ([]*schema.Message, error) {
	promptContent, err := os.ReadFile(input.PromptPath)
	if err != nil {
		return nil, fmt.Errorf("read battle prompt: %w", err)
	}

	cardADesc := formatCardForPrompt(input.CardA)
	cardBDesc := formatCardForPrompt(input.CardB)

	userContent := fmt.Sprintf("卡牌A人设：\n%s\n\n卡牌B人设：\n%s\n\n请开始对决。", cardADesc, cardBDesc)

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: string(promptContent),
		},
		{
			Role:    schema.User,
			Content: userContent,
		},
	}
	return messages, nil
}

func formatCardForPrompt(uc *model.UserCard) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("名称：%s\n", uc.CardName))
	sb.WriteString(fmt.Sprintf("性格：%s\n", uc.Persona))
	sb.WriteString("招式：\n")
	for _, s := range uc.Skills {
		sb.WriteString(fmt.Sprintf("- %s：%s\n", s.Name, s.Description))
	}
	sb.WriteString(fmt.Sprintf("垃圾话风格：%s\n", uc.TrashTalkStyle))
	return sb.String()
}

// ParseBattleResponse parses the LLM response into round reports.
func ParseBattleResponse(content string) ([]model.RoundReport, error) {
	cleaned := strings.TrimSpace(content)

	// Strip markdown code block if present
	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		start, end := 1, len(lines)-1
		if end > start {
			cleaned = strings.Join(lines[start:end], "\n")
		}
	}

	// Try direct parse
	var reports []model.RoundReport
	if err := json.Unmarshal([]byte(cleaned), &reports); err == nil {
		if len(reports) > 0 {
			return reports, nil
		}
	}

	// Fallback: extract JSON array with regex
	re := regexp.MustCompile(`\[[\s\S]*\]`)
	match := re.FindString(cleaned)
	if match != "" {
		if err := json.Unmarshal([]byte(match), &reports); err == nil && len(reports) > 0 {
			return reports, nil
		}
	}

	return nil, fmt.Errorf("failed to parse battle response: %s", content[:min(len(content), 300)])
}

// DetermineWinner calculates total damage and determines winner.
func DetermineWinner(reports []model.RoundReport, cardA, cardB *model.UserCard) string {
	damageToB := 0 // damage dealt by card A
	damageToA := 0 // damage dealt by card B

	for _, r := range reports {
		if r.Attacker == cardA.CardName {
			damageToB += r.Damage
		} else {
			damageToA += r.Damage
		}
	}

	// The one who dealt more total damage wins
	if damageToB >= damageToA {
		return cardA.ID
	}
	return cardB.ID
}
```

- [ ] **Step 2: Create graph_battle.go**

Create `internal/engine/graph_battle.go`:

```go
package engine

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"cyber-brawl-monolith/internal/config"
	internalModel "cyber-brawl-monolith/internal/model"
)

// BattleEngine handles AI-powered battle generation.
type BattleEngine struct {
	chatModel  model.ChatModel
	promptPath string
	retryCount int
}

func NewBattleEngine(ctx context.Context, cfg *config.EngineConfig) (*BattleEngine, error) {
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
	}, nil
}

// GenerateBattle runs the battle generation pipeline.
func (e *BattleEngine) GenerateBattle(ctx context.Context, cardA, cardB *internalModel.UserCard) (*BattleOutput, error) {
	input := &BattleInput{
		CardA:      cardA,
		CardB:      cardB,
		PromptPath: e.promptPath,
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

		reports, err := ParseBattleResponse(resp.Content)
		if err != nil {
			lastErr = err
			// Add format hint for retry
			messages = append(messages, &schema.Message{
				Role:    schema.Assistant,
				Content: resp.Content,
			}, &schema.Message{
				Role:    schema.User,
				Content: "输出格式错误，请严格按照JSON数组格式重新输出，不要包含任何多余文字。",
			})
			continue
		}

		winnerID := DetermineWinner(reports, cardA, cardB)
		return &BattleOutput{
			Reports:      reports,
			WinnerCardID: winnerID,
		}, nil
	}
	return nil, fmt.Errorf("battle generation failed after %d attempts: %w", e.retryCount+1, lastErr)
}

// BuildBattleGraph creates a compiled Eino Graph for the battle pipeline.
func BuildBattleGraph(ctx context.Context, chatModel model.ChatModel, promptPath string) (compose.Runnable[*BattleInput, *BattleOutput], error) {
	graph := compose.NewGraph[*BattleInput, *BattleOutput]()

	// Node 1: Build prompt messages and call LLM
	generateFn := compose.InvokableLambda(func(ctx context.Context, input *BattleInput) (*schema.Message, error) {
		input.PromptPath = promptPath
		messages, err := BuildBattlePromptMessages(input)
		if err != nil {
			return nil, err
		}
		return chatModel.Generate(ctx, messages)
	})

	// Node 2: Parse result and determine winner
	parseFn := compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*BattleOutput, error) {
		reports, err := ParseBattleResponse(msg.Content)
		if err != nil {
			return nil, err
		}
		// Note: winner determination requires card info which isn't available here
		// In the graph version, we'd need to pass through state
		return &BattleOutput{Reports: reports}, nil
	})

	_ = graph.AddLambdaNode("generate", generateFn)
	_ = graph.AddLambdaNode("parse", parseFn)
	_ = graph.AddEdge(compose.START, "generate")
	_ = graph.AddEdge("generate", "parse")
	_ = graph.AddEdge("parse", compose.END)

	return graph.Compile(ctx)
}
```

- [ ] **Step 3: Verify compilation**

```bash
go build ./internal/engine/
```

Expected: Build succeeds.

- [ ] **Step 4: Commit**

```bash
git add internal/engine/nodes_battle.go internal/engine/graph_battle.go
git commit -m "feat: battle engine with Eino graph pipeline"
```

---

## Task 9: Service Layer

**Files:**
- Create: `internal/service/card_service.go`
- Create: `internal/service/match_service.go`
- Create: `internal/service/battle_service.go`

- [ ] **Step 1: Create card_service.go**

Create `internal/service/card_service.go`:

```go
package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type CardService struct {
	store       *store.SQLiteStore
	awakenEngine *engine.AwakenEngine
	uploadDir   string
}

func NewCardService(store *store.SQLiteStore, awakenEngine *engine.AwakenEngine, uploadDir string) *CardService {
	return &CardService{
		store:       store,
		awakenEngine: awakenEngine,
		uploadDir:   uploadDir,
	}
}

type AwakenResult struct {
	UserCardID         string        `json:"user_card_id"`
	CardID             string        `json:"card_id"`
	CardName           string        `json:"card_name"`
	RecognizedFromImage bool         `json:"recognized_from_image"`
	Persona            string        `json:"persona"`
	Skills             []model.Skill `json:"skills"`
	TrashTalkStyle     string        `json:"trash_talk_style"`
	Score              int           `json:"score"`
}

func (s *CardService) Awaken(ctx context.Context, userID string, file multipart.File, header *multipart.FileHeader, cardID string) (*AwakenResult, error) {
	// Ensure user exists
	if err := s.store.EnsureUser(userID); err != nil {
		return nil, fmt.Errorf("ensure user: %w", err)
	}

	// Save uploaded file
	imageURL, err := s.saveUpload(file, header)
	if err != nil {
		return nil, fmt.Errorf("save upload: %w", err)
	}

	// Read file for base64
	file.Seek(0, 0)
	imageData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	// Run AI recognition
	output, err := s.awakenEngine.Recognize(ctx, imageBase64, mimeType)
	if err != nil {
		return nil, fmt.Errorf("recognize card: %w", err)
	}

	result := output.RecognizeResult

	// Determine card ID
	actualCardID := cardID
	if actualCardID == "" {
		actualCardID = "card_" + uuid.New().String()[:8]
	}

	// Create user card
	uc := &model.UserCard{
		UserID:         userID,
		CardID:         actualCardID,
		CardName:       result.CardName,
		Persona:        result.Persona,
		Skills:         result.Skills,
		TrashTalkStyle: result.TrashTalkStyle,
		ImageURL:       imageURL,
		Score:          1000,
		AwakenedAt:     time.Now(),
	}

	if err := s.store.CreateUserCard(uc); err != nil {
		return nil, fmt.Errorf("create user card: %w", err)
	}

	return &AwakenResult{
		UserCardID:         uc.ID,
		CardID:             actualCardID,
		CardName:           result.CardName,
		RecognizedFromImage: true,
		Persona:            result.Persona,
		Skills:             result.Skills,
		TrashTalkStyle:     result.TrashTalkStyle,
		Score:              1000,
	}, nil
}

func (s *CardService) ListCards(userID string) ([]*model.UserCard, error) {
	return s.store.ListUserCards(userID)
}

func (s *CardService) saveUpload(file multipart.File, header *multipart.FileHeader) (string, error) {
	os.MkdirAll(s.uploadDir, 0755)
	ext := filepath.Ext(header.Filename)
	filename := uuid.New().String() + ext
	dst, err := os.Create(filepath.Join(s.uploadDir, filename))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	file.Seek(0, 0)
	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}
```

- [ ] **Step 2: Create match_service.go**

Create `internal/service/match_service.go`:

```go
package service

import (
	"context"

	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type MatchService struct {
	redis      *store.RedisStore
	sqlite     *store.SQLiteStore
	scoreRange int
}

func NewMatchService(redis *store.RedisStore, sqlite *store.SQLiteStore, scoreRange int) *MatchService {
	return &MatchService{
		redis:      redis,
		sqlite:     sqlite,
		scoreRange: scoreRange,
	}
}

// FindOpponent finds an opponent for the given user card.
// Tries Redis queue first, falls back to random from DB.
func (s *MatchService) FindOpponent(ctx context.Context, userID string, myCard *model.UserCard) (*model.UserCard, error) {
	// Try Redis match queue
	if s.redis != nil {
		// Try narrow range first
		opUID, opCardID, found, err := s.redis.FindOpponent(ctx, userID, myCard.Score, s.scoreRange)
		if err == nil && found {
			uc, err := s.sqlite.GetUserCard(opCardID)
			if err == nil {
				_ = opUID // opponent user ID from redis
				return uc, nil
			}
		}

		// Try wider range
		opUID, opCardID, found, err = s.redis.FindOpponent(ctx, userID, myCard.Score, s.scoreRange*2)
		if err == nil && found {
			uc, err := s.sqlite.GetUserCard(opCardID)
			if err == nil {
				_ = opUID
				return uc, nil
			}
		}
	}

	// Fallback: random from DB
	return s.sqlite.GetRandomUserCard(userID)
}

// JoinQueue adds a card to the match queue.
func (s *MatchService) JoinQueue(ctx context.Context, userID, userCardID string, score int) error {
	if s.redis == nil {
		return nil
	}
	return s.redis.JoinQueue(ctx, userID, userCardID, score)
}
```

- [ ] **Step 3: Create battle_service.go**

Create `internal/service/battle_service.go`:

```go
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type BattleService struct {
	sqlite       *store.SQLiteStore
	matchSvc     *MatchService
	battleEngine *engine.BattleEngine
	winScore     int
	loseScore    int
}

func NewBattleService(
	sqlite *store.SQLiteStore,
	matchSvc *MatchService,
	battleEngine *engine.BattleEngine,
	winScore, loseScore int,
) *BattleService {
	return &BattleService{
		sqlite:       sqlite,
		matchSvc:     matchSvc,
		battleEngine: battleEngine,
		winScore:     winScore,
		loseScore:    loseScore,
	}
}

type BattleResult struct {
	BattleID     string              `json:"battle_id"`
	MyCard       CardBrief           `json:"my_card"`
	OpponentCard CardBrief           `json:"opponent_card"`
	Reports      []model.RoundReport `json:"reports"`
	Winner       string              `json:"winner"`
	ScoreChange  int                 `json:"score_change"`
}

type CardBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	HP   int    `json:"hp"`
}

func (s *BattleService) StartBattle(ctx context.Context, userID, userCardID string) (*BattleResult, error) {
	// Get my card
	myCard, err := s.sqlite.GetUserCard(userCardID)
	if err != nil {
		return nil, fmt.Errorf("get my card: %w", err)
	}
	if myCard.UserID != userID {
		return nil, fmt.Errorf("card does not belong to user")
	}

	// Find opponent
	opponent, err := s.matchSvc.FindOpponent(ctx, userID, myCard)
	if err != nil {
		return nil, fmt.Errorf("find opponent: %w", err)
	}

	// Run AI battle
	battleOutput, err := s.battleEngine.GenerateBattle(ctx, myCard, opponent)
	if err != nil {
		return nil, fmt.Errorf("generate battle: %w", err)
	}

	// Determine score change
	scoreChange := s.winScore
	if battleOutput.WinnerCardID != myCard.ID {
		scoreChange = -s.loseScore
	}

	// Update scores
	_ = s.sqlite.UpdateUserCardScore(myCard.ID, scoreChange)
	opponentScoreChange := -scoreChange
	if opponentScoreChange > 0 {
		opponentScoreChange = s.winScore
	} else {
		opponentScoreChange = -s.loseScore
	}
	_ = s.sqlite.UpdateUserCardScore(opponent.ID, opponentScoreChange)

	// Save battle record
	battleID := "b_" + uuid.New().String()[:8]
	record := &model.BattleRecord{
		ID:             battleID,
		AttackerUserID: userID,
		AttackerCardID: myCard.ID,
		DefenderUserID: opponent.UserID,
		DefenderCardID: opponent.ID,
		Reports:        battleOutput.Reports,
		WinnerCardID:   battleOutput.WinnerCardID,
		ScoreChange:    scoreChange,
		CreatedAt:      time.Now(),
	}
	_ = s.sqlite.CreateBattleRecord(record)

	return &BattleResult{
		BattleID:     battleID,
		MyCard:       CardBrief{ID: myCard.ID, Name: myCard.CardName, HP: 100},
		OpponentCard: CardBrief{ID: opponent.ID, Name: opponent.CardName, HP: 100},
		Reports:      battleOutput.Reports,
		Winner:       battleOutput.WinnerCardID,
		ScoreChange:  scoreChange,
	}, nil
}

func (s *BattleService) GetHistory(userID string, page, size int) ([]*model.BattleRecord, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 20
	}
	return s.sqlite.ListBattleRecords(userID, page, size)
}
```

- [ ] **Step 4: Verify compilation**

```bash
go build ./internal/service/
```

Expected: Build succeeds.

- [ ] **Step 5: Commit**

```bash
git add internal/service/
git commit -m "feat: service layer (card, match, battle)"
```

---

## Task 10: HTTP Handlers & Router

**Files:**
- Create: `internal/server/router.go`
- Create: `internal/server/handler_card.go`
- Create: `internal/server/handler_battle.go`

- [ ] **Step 1: Create router.go**

Create `internal/server/router.go`:

```go
package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"cyber-brawl-monolith/internal/service"
)

type Server struct {
	mux        *http.ServeMux
	cardSvc    *service.CardService
	battleSvc  *service.BattleService
	uploadDir  string
}

func NewServer(cardSvc *service.CardService, battleSvc *service.BattleService, uploadDir string) *Server {
	s := &Server{
		mux:       http.NewServeMux(),
		cardSvc:   cardSvc,
		battleSvc: battleSvc,
		uploadDir: uploadDir,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	// API routes
	s.mux.HandleFunc("POST /api/v1/card/awaken", s.handleCardAwaken)
	s.mux.HandleFunc("GET /api/v1/card/list", s.handleCardList)
	s.mux.HandleFunc("POST /api/v1/battle/match", s.handleBattleMatch)
	s.mux.HandleFunc("GET /api/v1/battle/history", s.handleBattleHistory)

	// Static file serving for uploads
	uploadsFS := http.StripPrefix("/uploads/", http.FileServer(http.Dir(s.uploadDir)))
	s.mux.Handle("/uploads/", uploadsFS)

	// Serve frontend static files (production)
	webDist := filepath.Join("web", "dist")
	s.mux.Handle("/", http.FileServer(http.Dir(webDist)))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS headers for development
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	s.mux.ServeHTTP(w, r)
}

// Response helpers

type apiResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeSuccess(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, apiResponse{Code: 0, Msg: "ok", Data: data})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiResponse{Code: -1, Msg: msg, Data: nil})
}
```

- [ ] **Step 2: Create handler_card.go**

Create `internal/server/handler_card.go`:

```go
package server

import (
	"net/http"
)

func (s *Server) handleCardAwaken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB max
		writeError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	userID := r.FormValue("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "image file is required")
		return
	}
	defer file.Close()

	cardID := r.FormValue("card_id") // optional

	result, err := s.cardSvc.Awaken(r.Context(), userID, file, header, cardID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, result)
}

func (s *Server) handleCardList(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	cards, err := s.cardSvc.ListCards(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]any{"cards": cards})
}
```

- [ ] **Step 3: Create handler_battle.go**

Create `internal/server/handler_battle.go`:

```go
package server

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type battleMatchRequest struct {
	UserID     string `json:"user_id"`
	UserCardID string `json:"user_card_id"`
}

func (s *Server) handleBattleMatch(w http.ResponseWriter, r *http.Request) {
	var req battleMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UserID == "" || req.UserCardID == "" {
		writeError(w, http.StatusBadRequest, "user_id and user_card_id are required")
		return
	}

	result, err := s.battleSvc.StartBattle(r.Context(), req.UserID, req.UserCardID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, result)
}

func (s *Server) handleBattleHistory(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))

	records, err := s.battleSvc.GetHistory(userID, page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]any{"records": records})
}
```

- [ ] **Step 4: Verify compilation**

```bash
go build ./internal/server/
```

Expected: Build succeeds.

- [ ] **Step 5: Commit**

```bash
git add internal/server/
git commit -m "feat: HTTP handlers and router"
```

---

## Task 11: WebSocket Hub

**Files:**
- Create: `internal/server/websocket.go`

- [ ] **Step 1: Create websocket.go**

Create `internal/server/websocket.go`:

```go
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// WSHub manages WebSocket connections.
type WSHub struct {
	mu      sync.RWMutex
	clients map[string]*websocket.Conn // userID -> conn
}

func NewWSHub() *WSHub {
	return &WSHub{
		clients: make(map[string]*websocket.Conn),
	}
}

type WSEvent struct {
	Type string `json:"type"` // battle_start, round_result, battle_end
	Data any    `json:"data"`
}

func (h *WSHub) HandleWS(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	h.mu.Lock()
	h.clients[userID] = conn
	h.mu.Unlock()

	// Keep connection alive, read messages (for ping/pong)
	go func() {
		defer func() {
			h.mu.Lock()
			delete(h.clients, userID)
			h.mu.Unlock()
			conn.Close()
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

// Send pushes an event to a specific user.
func (h *WSHub) Send(userID string, event WSEvent) {
	h.mu.RLock()
	conn, ok := h.clients[userID]
	h.mu.RUnlock()
	if !ok {
		return
	}

	data, _ := json.Marshal(event)
	conn.WriteMessage(websocket.TextMessage, data)
}
```

- [ ] **Step 2: Add WebSocket route to server**

Update the `routes()` method in `internal/server/router.go` — add the WebSocket hub to the Server struct and register the route.

Add field to Server struct:

```go
type Server struct {
	mux        *http.ServeMux
	cardSvc    *service.CardService
	battleSvc  *service.BattleService
	uploadDir  string
	wsHub      *WSHub
}
```

Update `NewServer`:

```go
func NewServer(cardSvc *service.CardService, battleSvc *service.BattleService, uploadDir string) *Server {
	s := &Server{
		mux:       http.NewServeMux(),
		cardSvc:   cardSvc,
		battleSvc: battleSvc,
		uploadDir: uploadDir,
		wsHub:     NewWSHub(),
	}
	s.routes()
	return s
}
```

Add to `routes()`:

```go
s.mux.HandleFunc("/ws", s.wsHub.HandleWS)
```

- [ ] **Step 3: Verify compilation**

```bash
go build ./internal/server/
```

Expected: Build succeeds.

- [ ] **Step 4: Commit**

```bash
git add internal/server/websocket.go internal/server/router.go
git commit -m "feat: WebSocket hub for real-time events"
```

---

## Task 12: Wire Everything in main.go

**Files:**
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Update main.go with full wiring**

Replace `cmd/server/main.go` with:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"cyber-brawl-monolith/internal/config"
	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/server"
	"cyber-brawl-monolith/internal/service"
	"cyber-brawl-monolith/internal/store"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()

	// Ensure data directory exists
	os.MkdirAll("data", 0755)
	os.MkdirAll(cfg.Server.UploadDir, 0755)

	// Initialize stores
	sqliteStore, err := store.NewSQLiteStore(cfg.Storage.SQLitePath)
	if err != nil {
		log.Fatalf("failed to init sqlite: %v", err)
	}
	defer sqliteStore.Close()

	var redisStore *store.RedisStore
	redisStore, err = store.NewRedisStore(cfg.Storage.RedisAddr, cfg.Storage.RedisPassword, cfg.Storage.RedisDB)
	if err != nil {
		log.Printf("WARNING: Redis unavailable, falling back to DB-only matching: %v", err)
		redisStore = nil
	} else {
		defer redisStore.Close()
	}

	// Initialize AI engines
	awakenEngine, err := engine.NewAwakenEngine(ctx, &cfg.Engine)
	if err != nil {
		log.Fatalf("failed to init awaken engine: %v", err)
	}

	battleEngine, err := engine.NewBattleEngine(ctx, &cfg.Engine)
	if err != nil {
		log.Fatalf("failed to init battle engine: %v", err)
	}

	// Initialize services
	cardSvc := service.NewCardService(sqliteStore, awakenEngine, cfg.Server.UploadDir)
	matchSvc := service.NewMatchService(redisStore, sqliteStore, cfg.Battle.MatchScoreRange)
	battleSvc := service.NewBattleService(sqliteStore, matchSvc, battleEngine, cfg.Battle.WinScore, cfg.Battle.LoseScore)

	// Initialize HTTP server
	srv := server.NewServer(cardSvc, battleSvc, cfg.Server.UploadDir)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Cyber Brawl server running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
```

- [ ] **Step 2: Remove old main.go**

Delete the original `main.go` in the project root (GoLand template):

```bash
rm /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/main.go
```

- [ ] **Step 3: Verify full build**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
go mod tidy
go build ./cmd/server/
```

Expected: Build succeeds.

- [ ] **Step 4: Commit**

```bash
git add cmd/server/main.go
git rm main.go 2>/dev/null || true
git add go.mod go.sum
git commit -m "feat: wire all components in main.go"
```

---

## Task 13: Frontend Scaffolding

**Files:**
- Create: `web/package.json`
- Create: `web/vite.config.ts`
- Create: `web/tsconfig.json`
- Create: `web/index.html`
- Create: `web/src/main.ts`
- Create: `web/src/App.vue`

- [ ] **Step 1: Initialize Vue project**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
mkdir -p web/src
```

Create `web/package.json`:

```json
{
  "name": "cyber-brawl-web",
  "private": true,
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vue-tsc && vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.4.0",
    "vue-router": "^4.3.0",
    "vant": "^4.8.0",
    "axios": "^1.7.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.0.0",
    "typescript": "^5.4.0",
    "vite": "^5.4.0",
    "vue-tsc": "^2.0.0",
    "sass": "^1.77.0",
    "@vant/auto-import-resolver": "^1.2.0",
    "unplugin-vue-components": "^0.27.0",
    "unplugin-auto-import": "^0.18.0"
  }
}
```

- [ ] **Step 2: Create vite.config.ts**

Create `web/vite.config.ts`:

```typescript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import Components from 'unplugin-vue-components/vite'
import { VantResolver } from '@vant/auto-import-resolver'

export default defineConfig({
  plugins: [
    vue(),
    Components({
      resolvers: [VantResolver()],
    }),
  ],
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
      },
      '/uploads': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
```

- [ ] **Step 3: Create tsconfig.json**

Create `web/tsconfig.json`:

```json
{
  "compilerOptions": {
    "target": "ES2020",
    "module": "ESNext",
    "moduleResolution": "bundler",
    "strict": true,
    "jsx": "preserve",
    "resolveJsonModule": true,
    "isolatedModules": true,
    "esModuleInterop": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "skipLibCheck": true,
    "noEmit": true,
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src/**/*.ts", "src/**/*.d.ts", "src/**/*.vue"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
```

Create `web/tsconfig.node.json`:

```json
{
  "compilerOptions": {
    "composite": true,
    "skipLibCheck": true,
    "module": "ESNext",
    "moduleResolution": "bundler",
    "allowSyntheticDefaultImports": true
  },
  "include": ["vite.config.ts"]
}
```

- [ ] **Step 4: Create index.html**

Create `web/index.html`:

```html
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no" />
  <title>赛博乱斗 Cyber Brawl</title>
</head>
<body>
  <div id="app"></div>
  <script type="module" src="/src/main.ts"></script>
</body>
</html>
```

- [ ] **Step 5: Create main.ts and App.vue**

Create `web/src/main.ts`:

```typescript
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import 'vant/lib/index.css'

const app = createApp(App)
app.use(router)
app.mount('#app')
```

Create `web/src/App.vue`:

```vue
<template>
  <router-view />
</template>

<script setup lang="ts">
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: #1a1a2e;
  color: #eee;
  min-height: 100vh;
}
</style>
```

Create `web/src/env.d.ts`:

```typescript
/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}
```

- [ ] **Step 6: Install dependencies**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web
npm install
```

Expected: Install completes without errors.

- [ ] **Step 7: Commit**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
git add web/package.json web/package-lock.json web/vite.config.ts web/tsconfig.json web/tsconfig.node.json web/index.html web/src/
git commit -m "feat: Vue 3 frontend scaffolding with Vite"
```

---

## Task 14: Frontend Router & API Client

**Files:**
- Create: `web/src/router/index.ts`
- Create: `web/src/api/index.ts`
- Create: `web/src/composables/useWebSocket.ts`

- [ ] **Step 1: Create router**

Create `web/src/router/index.ts`:

```typescript
import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'Home', component: () => import('../views/Home.vue') },
  { path: '/awaken', name: 'Awaken', component: () => import('../views/Awaken.vue') },
  { path: '/battle', name: 'Battle', component: () => import('../views/Battle.vue') },
  { path: '/history', name: 'History', component: () => import('../views/History.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
```

- [ ] **Step 2: Create API client**

Create `web/src/api/index.ts`:

```typescript
import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000, // LLM calls can be slow
})

export interface Skill {
  name: string
  description: string
}

export interface AwakenResponse {
  code: number
  msg: string
  data: {
    user_card_id: string
    card_id: string
    card_name: string
    recognized_from_image: boolean
    persona: string
    skills: Skill[]
    trash_talk_style: string
    score: number
  }
}

export interface UserCard {
  id: string
  user_id: string
  card_id: string
  card_name: string
  persona: string
  skills: Skill[]
  trash_talk_style: string
  image_url: string
  score: number
  awakened_at: string
}

export interface RoundReport {
  round: number
  attacker: string
  action: string
  trash_talk: string
  damage: number
}

export interface BattleResponse {
  code: number
  msg: string
  data: {
    battle_id: string
    my_card: { id: string; name: string; hp: number }
    opponent_card: { id: string; name: string; hp: number }
    reports: RoundReport[]
    winner: string
    score_change: number
  }
}

// MVP: hardcoded user_id for simplicity
const USER_ID = 'user_001'

export function getUserId(): string {
  return USER_ID
}

export async function awakenCard(image: File, cardId?: string): Promise<AwakenResponse> {
  const form = new FormData()
  form.append('user_id', USER_ID)
  form.append('image', image)
  if (cardId) form.append('card_id', cardId)
  const { data } = await api.post('/card/awaken', form)
  return data
}

export async function listCards(): Promise<{ code: number; data: { cards: UserCard[] } }> {
  const { data } = await api.get('/card/list', { params: { user_id: USER_ID } })
  return data
}

export async function startBattle(userCardId: string): Promise<BattleResponse> {
  const { data } = await api.post('/battle/match', {
    user_id: USER_ID,
    user_card_id: userCardId,
  })
  return data
}

export async function getBattleHistory(page = 1, size = 20) {
  const { data } = await api.get('/battle/history', {
    params: { user_id: USER_ID, page, size },
  })
  return data
}
```

- [ ] **Step 3: Create WebSocket composable**

Create `web/src/composables/useWebSocket.ts`:

```typescript
import { ref, onUnmounted } from 'vue'
import { getUserId } from '../api'

export interface WSEvent {
  type: string
  data: any
}

export function useWebSocket() {
  const connected = ref(false)
  const lastEvent = ref<WSEvent | null>(null)
  let ws: WebSocket | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null

  function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = window.location.host
    const url = `${protocol}//${host}/ws?user_id=${getUserId()}`

    ws = new WebSocket(url)

    ws.onopen = () => {
      connected.value = true
    }

    ws.onmessage = (event) => {
      try {
        lastEvent.value = JSON.parse(event.data)
      } catch {}
    }

    ws.onclose = () => {
      connected.value = false
      // Reconnect after 3s
      reconnectTimer = setTimeout(connect, 3000)
    }

    ws.onerror = () => {
      ws?.close()
    }
  }

  function disconnect() {
    if (reconnectTimer) clearTimeout(reconnectTimer)
    ws?.close()
    ws = null
  }

  onUnmounted(disconnect)

  return { connected, lastEvent, connect, disconnect }
}
```

- [ ] **Step 4: Commit**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
git add web/src/router/ web/src/api/ web/src/composables/
git commit -m "feat: frontend router, API client, WebSocket composable"
```

---

## Task 15: Frontend Views — Home & Awaken

**Files:**
- Create: `web/src/views/Home.vue`
- Create: `web/src/views/Awaken.vue`
- Create: `web/src/components/CardItem.vue`

- [ ] **Step 1: Create CardItem component**

Create `web/src/components/CardItem.vue`:

```vue
<template>
  <div class="card-item" @click="$emit('select', card)">
    <img v-if="card.image_url" :src="card.image_url" class="card-image" />
    <div v-else class="card-image placeholder">{{ card.card_name[0] }}</div>
    <div class="card-info">
      <div class="card-name">{{ card.card_name }}</div>
      <div class="card-score">积分: {{ card.score }}</div>
      <div class="card-persona">{{ card.persona }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { UserCard } from '../api'

defineProps<{ card: UserCard }>()
defineEmits<{ select: [card: UserCard] }>()
</script>

<style scoped>
.card-item {
  display: flex;
  gap: 12px;
  padding: 12px;
  background: #16213e;
  border-radius: 12px;
  border: 1px solid #0f3460;
  cursor: pointer;
  transition: transform 0.2s;
}
.card-item:active {
  transform: scale(0.97);
}
.card-image {
  width: 60px;
  height: 60px;
  border-radius: 8px;
  object-fit: cover;
}
.card-image.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  background: #e94560;
  font-size: 24px;
  font-weight: bold;
}
.card-info {
  flex: 1;
  min-width: 0;
}
.card-name {
  font-size: 16px;
  font-weight: bold;
  color: #fff;
}
.card-score {
  font-size: 12px;
  color: #e94560;
  margin-top: 2px;
}
.card-persona {
  font-size: 12px;
  color: #aaa;
  margin-top: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
```

- [ ] **Step 2: Create Home view**

Create `web/src/views/Home.vue`:

```vue
<template>
  <div class="home">
    <header class="header">
      <h1>赛博乱斗</h1>
      <p>Cyber Brawl</p>
    </header>

    <div class="actions">
      <van-button type="primary" block round @click="$router.push('/awaken')">
        拍照觉醒
      </van-button>
    </div>

    <div class="card-list">
      <h2>我的卡牌</h2>
      <div v-if="loading" class="loading">
        <van-loading />
      </div>
      <div v-else-if="cards.length === 0" class="empty">
        还没有觉醒的卡牌，快去拍照觉醒吧！
      </div>
      <div v-else class="cards">
        <CardItem
          v-for="card in cards"
          :key="card.id"
          :card="card"
          @select="goToBattle"
        />
      </div>
    </div>

    <div class="nav-bar">
      <van-button size="small" @click="$router.push('/history')">战绩</van-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { listCards, type UserCard } from '../api'
import CardItem from '../components/CardItem.vue'

const router = useRouter()
const cards = ref<UserCard[]>([])
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await listCards()
    cards.value = res.data.cards || []
  } finally {
    loading.value = false
  }
})

function goToBattle(card: UserCard) {
  router.push({ path: '/battle', query: { card_id: card.id } })
}
</script>

<style scoped>
.home {
  padding: 20px 16px;
  min-height: 100vh;
}
.header {
  text-align: center;
  margin-bottom: 24px;
}
.header h1 {
  font-size: 28px;
  color: #e94560;
}
.header p {
  color: #666;
  font-size: 14px;
}
.actions {
  margin-bottom: 24px;
}
.card-list h2 {
  font-size: 18px;
  margin-bottom: 12px;
}
.cards {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.empty, .loading {
  text-align: center;
  padding: 40px 0;
  color: #666;
}
.nav-bar {
  position: fixed;
  bottom: 20px;
  right: 20px;
}
</style>
```

- [ ] **Step 3: Create Awaken view**

Create `web/src/views/Awaken.vue`:

```vue
<template>
  <div class="awaken">
    <van-nav-bar title="卡牌觉醒" left-arrow @click-left="$router.back()" />

    <div v-if="!result" class="upload-section">
      <div class="upload-area" @click="triggerUpload">
        <img v-if="previewUrl" :src="previewUrl" class="preview" />
        <div v-else class="upload-placeholder">
          <van-icon name="photograph" size="48" />
          <p>点击拍照或选择图片</p>
        </div>
      </div>
      <input ref="fileInput" type="file" accept="image/*" capture="environment" hidden @change="onFileChange" />

      <van-button
        v-if="selectedFile"
        type="primary"
        block
        round
        :loading="loading"
        loading-text="AI 正在唤醒你的卡牌..."
        @click="doAwaken"
      >
        开始觉醒
      </van-button>
    </div>

    <div v-else class="result-section">
      <div class="result-card">
        <h2>{{ result.card_name }}</h2>
        <p class="persona">{{ result.persona }}</p>
        <div class="skills">
          <div v-for="skill in result.skills" :key="skill.name" class="skill">
            <strong>{{ skill.name }}</strong>：{{ skill.description }}
          </div>
        </div>
        <p class="style">垃圾话风格：{{ result.trash_talk_style }}</p>
      </div>
      <van-button type="success" block round @click="$router.push('/')">
        觉醒成功！返回首页
      </van-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { awakenCard, type AwakenResponse } from '../api'
import { showToast } from 'vant'

const fileInput = ref<HTMLInputElement>()
const selectedFile = ref<File | null>(null)
const previewUrl = ref('')
const loading = ref(false)
const result = ref<AwakenResponse['data'] | null>(null)

function triggerUpload() {
  fileInput.value?.click()
}

function onFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    selectedFile.value = file
    previewUrl.value = URL.createObjectURL(file)
  }
}

async function doAwaken() {
  if (!selectedFile.value) return
  loading.value = true
  try {
    const res = await awakenCard(selectedFile.value)
    if (res.code === 0) {
      result.value = res.data
    } else {
      showToast(res.msg || '觉醒失败')
    }
  } catch (err: any) {
    showToast(err.message || '网络错误')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.awaken {
  min-height: 100vh;
}
.upload-section {
  padding: 20px 16px;
}
.upload-area {
  width: 100%;
  aspect-ratio: 3/4;
  border: 2px dashed #0f3460;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 20px;
  overflow: hidden;
  cursor: pointer;
}
.upload-placeholder {
  text-align: center;
  color: #666;
}
.preview {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.result-section {
  padding: 20px 16px;
}
.result-card {
  background: #16213e;
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 20px;
  border: 1px solid #e94560;
}
.result-card h2 {
  color: #e94560;
  margin-bottom: 8px;
}
.persona {
  color: #ccc;
  margin-bottom: 12px;
}
.skills {
  margin-bottom: 12px;
}
.skill {
  font-size: 14px;
  color: #aaa;
  margin-bottom: 4px;
}
.style {
  font-size: 13px;
  color: #e94560;
}
</style>
```

- [ ] **Step 4: Commit**

```bash
git add web/src/views/Home.vue web/src/views/Awaken.vue web/src/components/CardItem.vue
git commit -m "feat: Home and Awaken pages"
```

---

## Task 16: Frontend Views — Battle & History

**Files:**
- Create: `web/src/views/Battle.vue`
- Create: `web/src/views/History.vue`
- Create: `web/src/components/BattleRound.vue`
- Create: `web/src/components/HpBar.vue`

- [ ] **Step 1: Create HpBar component**

Create `web/src/components/HpBar.vue`:

```vue
<template>
  <div class="hp-bar">
    <div class="hp-fill" :style="{ width: percentage + '%', background: color }"></div>
    <span class="hp-text">{{ current }}/{{ max }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ current: number; max: number }>()

const percentage = computed(() => Math.max(0, (props.current / props.max) * 100))
const color = computed(() => {
  if (percentage.value > 60) return '#4caf50'
  if (percentage.value > 30) return '#ff9800'
  return '#e94560'
})
</script>

<style scoped>
.hp-bar {
  position: relative;
  height: 20px;
  background: #333;
  border-radius: 10px;
  overflow: hidden;
}
.hp-fill {
  height: 100%;
  border-radius: 10px;
  transition: width 0.8s ease;
}
.hp-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 11px;
  font-weight: bold;
  color: #fff;
  text-shadow: 0 1px 2px rgba(0,0,0,0.5);
}
</style>
```

- [ ] **Step 2: Create BattleRound component**

Create `web/src/components/BattleRound.vue`:

```vue
<template>
  <div class="battle-round" :class="{ active: visible }">
    <div class="round-header">第 {{ report.round }} 回合</div>
    <div class="attacker">{{ report.attacker }}</div>
    <div class="action">使出 【{{ report.action }}】</div>
    <div class="trash-talk">"{{ report.trash_talk }}"</div>
    <div class="damage">-{{ report.damage }} HP</div>
  </div>
</template>

<script setup lang="ts">
import type { RoundReport } from '../api'

defineProps<{ report: RoundReport; visible: boolean }>()
</script>

<style scoped>
.battle-round {
  background: #16213e;
  border-radius: 12px;
  padding: 16px;
  border: 1px solid #0f3460;
  opacity: 0;
  transform: translateY(20px);
  transition: all 0.5s ease;
}
.battle-round.active {
  opacity: 1;
  transform: translateY(0);
}
.round-header {
  font-size: 12px;
  color: #666;
  margin-bottom: 8px;
}
.attacker {
  font-size: 18px;
  font-weight: bold;
  color: #e94560;
}
.action {
  font-size: 14px;
  color: #fff;
  margin: 4px 0;
}
.trash-talk {
  font-size: 14px;
  color: #ffd700;
  font-style: italic;
  margin: 8px 0;
  padding: 8px;
  background: rgba(255, 215, 0, 0.1);
  border-radius: 8px;
}
.damage {
  font-size: 20px;
  font-weight: bold;
  color: #e94560;
}
</style>
```

- [ ] **Step 3: Create Battle view**

Create `web/src/views/Battle.vue`:

```vue
<template>
  <div class="battle">
    <van-nav-bar title="赛博乱斗" left-arrow @click-left="$router.back()" />

    <!-- Loading state -->
    <div v-if="loading" class="battle-loading">
      <van-loading size="48" />
      <p>正在匹配对手并生成战报...</p>
    </div>

    <!-- Battle playback -->
    <div v-else-if="battleData" class="battle-arena">
      <div class="fighters">
        <div class="fighter left">
          <div class="name">{{ battleData.my_card.name }}</div>
          <HpBar :current="myHp" :max="100" />
        </div>
        <div class="vs">VS</div>
        <div class="fighter right">
          <div class="name">{{ battleData.opponent_card.name }}</div>
          <HpBar :current="opponentHp" :max="100" />
        </div>
      </div>

      <div class="rounds">
        <BattleRound
          v-for="(report, idx) in battleData.reports"
          :key="idx"
          :report="report"
          :visible="idx < currentRound"
        />
      </div>

      <!-- Result -->
      <div v-if="showResult" class="result">
        <div class="result-text" :class="isWin ? 'win' : 'lose'">
          {{ isWin ? '胜利！' : '失败...' }}
        </div>
        <div class="score-change">
          积分 {{ battleData.score_change > 0 ? '+' : '' }}{{ battleData.score_change }}
        </div>
        <van-button type="primary" round block @click="$router.push('/')">
          返回首页
        </van-button>
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="error">
      <p>{{ error }}</p>
      <van-button @click="$router.back()">返回</van-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { startBattle, type BattleResponse } from '../api'
import BattleRound from '../components/BattleRound.vue'
import HpBar from '../components/HpBar.vue'

const route = useRoute()
const loading = ref(true)
const error = ref('')
const battleData = ref<BattleResponse['data'] | null>(null)
const currentRound = ref(0)
const showResult = ref(false)

const myHp = ref(100)
const opponentHp = ref(100)

const isWin = computed(() => {
  if (!battleData.value) return false
  return battleData.value.winner === battleData.value.my_card.id
})

onMounted(async () => {
  const cardId = route.query.card_id as string
  if (!cardId) {
    error.value = '请先选择一张卡牌'
    loading.value = false
    return
  }

  try {
    const res = await startBattle(cardId)
    if (res.code === 0) {
      battleData.value = res.data
      // Start playback animation
      playBattle()
    } else {
      error.value = res.msg || '对战失败'
    }
  } catch (err: any) {
    error.value = err.message || '网络错误'
  } finally {
    loading.value = false
  }
})

function playBattle() {
  if (!battleData.value) return
  const reports = battleData.value.reports
  let round = 0

  const timer = setInterval(() => {
    if (round >= reports.length) {
      clearInterval(timer)
      showResult.value = true
      return
    }

    currentRound.value = round + 1
    const report = reports[round]

    // Apply damage to HP bars
    if (report.attacker === battleData.value!.my_card.name) {
      opponentHp.value = Math.max(0, opponentHp.value - report.damage)
    } else {
      myHp.value = Math.max(0, myHp.value - report.damage)
    }

    round++
  }, 2500)
}
</script>

<style scoped>
.battle {
  min-height: 100vh;
}
.battle-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  color: #666;
  gap: 16px;
}
.battle-arena {
  padding: 16px;
}
.fighters {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}
.fighter {
  flex: 1;
}
.fighter .name {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 4px;
  text-align: center;
}
.vs {
  font-size: 20px;
  font-weight: bold;
  color: #e94560;
}
.rounds {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 24px;
}
.result {
  text-align: center;
  padding: 20px;
}
.result-text {
  font-size: 32px;
  font-weight: bold;
  margin-bottom: 8px;
}
.result-text.win { color: #4caf50; }
.result-text.lose { color: #e94560; }
.score-change {
  font-size: 18px;
  color: #ffd700;
  margin-bottom: 20px;
}
.error {
  text-align: center;
  padding: 40px 20px;
  color: #e94560;
}
</style>
```

- [ ] **Step 4: Create History view**

Create `web/src/views/History.vue`:

```vue
<template>
  <div class="history">
    <van-nav-bar title="战绩记录" left-arrow @click-left="$router.back()" />

    <div class="history-list">
      <van-loading v-if="loading" />
      <div v-else-if="records.length === 0" class="empty">暂无战绩</div>
      <div v-else>
        <div v-for="record in records" :key="record.id" class="record-item">
          <div class="record-header">
            <span class="result-badge" :class="isWin(record) ? 'win' : 'lose'">
              {{ isWin(record) ? '胜' : '负' }}
            </span>
            <span class="time">{{ formatTime(record.created_at) }}</span>
          </div>
          <div class="record-detail">
            积分变动: {{ record.score_change > 0 ? '+' : '' }}{{ record.score_change }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getBattleHistory, getUserId } from '../api'

interface BattleRecord {
  id: string
  attacker_user_id: string
  attacker_card_id: string
  winner_card_id: string
  score_change: number
  created_at: string
}

const loading = ref(true)
const records = ref<BattleRecord[]>([])

onMounted(async () => {
  try {
    const res = await getBattleHistory()
    records.value = res.data?.records || []
  } finally {
    loading.value = false
  }
})

function isWin(record: BattleRecord): boolean {
  return record.score_change > 0
}

function formatTime(t: string): string {
  return new Date(t).toLocaleString('zh-CN')
}
</script>

<style scoped>
.history {
  min-height: 100vh;
}
.history-list {
  padding: 16px;
}
.empty {
  text-align: center;
  padding: 40px;
  color: #666;
}
.record-item {
  background: #16213e;
  border-radius: 12px;
  padding: 12px 16px;
  margin-bottom: 8px;
  border: 1px solid #0f3460;
}
.record-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.result-badge {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: bold;
}
.result-badge.win {
  background: rgba(76, 175, 80, 0.2);
  color: #4caf50;
}
.result-badge.lose {
  background: rgba(233, 69, 96, 0.2);
  color: #e94560;
}
.time {
  font-size: 12px;
  color: #666;
}
.record-detail {
  margin-top: 4px;
  font-size: 14px;
  color: #aaa;
}
</style>
```

- [ ] **Step 5: Verify frontend builds**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith/web
npx vue-tsc --noEmit
npx vite build
```

Expected: Build succeeds, outputs to `web/dist/`.

- [ ] **Step 6: Commit**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
git add web/src/views/ web/src/components/
git commit -m "feat: Battle and History pages with animation playback"
```

---

## Task 17: Docker Compose & Final Integration

**Files:**
- Create: `docker-compose.yml`
- Create: `.gitignore`

- [ ] **Step 1: Create docker-compose.yml**

Create `docker-compose.yml`:

```yaml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - QWEN_VL_API_KEY=${QWEN_VL_API_KEY}
      - DEEPSEEK_API_KEY=${DEEPSEEK_API_KEY}
    volumes:
      - ./data:/app/data
      - ./uploads:/app/uploads
      - ./assets:/app/assets
      - ./config.yaml:/app/config.yaml
    depends_on:
      - redis

volumes:
  redis_data:
```

- [ ] **Step 2: Create .gitignore**

Create `.gitignore`:

```
# Binaries
/cmd/server/server
*.exe

# Data
/data/
/uploads/

# Frontend
/web/node_modules/
/web/dist/

# IDE
.idea/
.vscode/

# OS
.DS_Store

# Environment
.env
*.env.local
```

- [ ] **Step 3: Create Dockerfile**

Create `Dockerfile`:

```dockerfile
FROM golang:1.22-alpine AS backend-builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o server ./cmd/server/

FROM node:22-alpine AS frontend-builder
WORKDIR /build
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend-builder /build/server .
COPY --from=frontend-builder /build/dist ./web/dist/
COPY assets/ ./assets/
COPY config.yaml .
EXPOSE 8080
CMD ["./server"]
```

- [ ] **Step 4: Full end-to-end verification**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
go mod tidy
go build ./cmd/server/
cd web && npm run build && cd ..
```

Expected: Both backend and frontend build successfully.

- [ ] **Step 5: Commit**

```bash
git add docker-compose.yml Dockerfile .gitignore
git commit -m "feat: Docker deployment and gitignore"
```

---

## Task 18: Final Verification & Cleanup

- [ ] **Step 1: Run the backend**

```bash
cd /Users/wangxinfeng/GolandProjects/cyber-brawl-monolith
go run ./cmd/server/
```

Expected: Server starts, prints "Cyber Brawl server running at http://localhost:8080". (Redis warning is OK if Redis isn't running locally.)

- [ ] **Step 2: Test health with curl**

```bash
curl http://localhost:8080/api/v1/card/list?user_id=test_user
```

Expected: Returns `{"code":0,"msg":"ok","data":{"cards":null}}` (empty list, no error).

- [ ] **Step 3: Final commit**

```bash
git add -A
git status
git commit -m "chore: final cleanup and verification" --allow-empty
```
