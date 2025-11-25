package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	content := `{
		"gemini_api_key": "test-key",
		"archive_path": "test-archive.zip",
		"criteria": {
			"forbidden_words": ["bad"],
			"professional_check": true
		}
	}`

	tmpfile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.GeminiAPIKey != "test-key" {
		t.Errorf("Expected api key 'test-key', got '%s'", cfg.GeminiAPIKey)
	}
	if len(cfg.Criteria.ForbiddenWords) != 1 {
		t.Errorf("Expected 1 forbidden word")
	}
}
