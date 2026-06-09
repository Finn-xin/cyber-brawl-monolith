package config

import (
	"os"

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
	PromptsDir    string                     `yaml:"prompts_dir"`
	SkillsDir     string                     `yaml:"skills_dir"`
	RetryCount    int                        `yaml:"retry_count"`
	UploadBaseURL string                     `yaml:"upload_base_url"`
	Nodes         map[string]NodeModelConfig `yaml:"nodes"`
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

	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
