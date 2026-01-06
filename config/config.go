package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ChatModel         string `json:"chat_model"`
	EmbedModel        string `json:"embed_model"`
	ObsidianDir       string `json:"obsidian_dir"`
	VectorStorePath   string `json:"vector_store_path"`
	ChunkSize         int    `json:"chunk_size"`
	NContextDocuments int    `json:"n_context_documents"`
}

// defaults (if no file exists)
func Default() *Config {
	return &Config{
		ChatModel:         "llama2",
		EmbedModel:        "nomic-embed-text",
		ObsidianDir:       expandHome("~/notes"),
		VectorStorePath:   expandHome("~/.asteroid-blues/vectors"),
		ChunkSize:         500,
		NContextDocuments: 4,
	}
}

// load and read config from json
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// expand ~ in paths
	cfg.ObsidianDir = expandHome(cfg.ObsidianDir)
	cfg.VectorStorePath = expandHome(cfg.VectorStorePath)

	return &cfg, nil
}

// expand ~ to full path
func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
