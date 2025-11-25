package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Criteria struct {
	ForbiddenWords    []string `json:"forbidden_words"`
	ProfessionalCheck bool     `json:"professional_check"`
	Tone              string   `json:"tone"`
	ExcludePolitics   bool     `json:"exclude_politics"`
}

type Config struct {
	GeminiAPIKey string   `json:"gemini_api_key"`
	ArchivePath  string   `json:"archive_path"`
	Criteria     Criteria `json:"criteria"`
}

func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	if cfg.GeminiAPIKey == "" {
		return nil, fmt.Errorf("gemini_api_key is required")
	}
	if cfg.ArchivePath == "" {
		return nil, fmt.Errorf("archive_path is required")
	}

	return &cfg, nil
}
