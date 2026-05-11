package config

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type Config struct {
	Variables   map[string]string `json:"variables"`
	TemplatesFS fs.FS
}

const (
	NameConfigFile = "config.json"
)

func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}

	confPath := filepath.Join(home, ".config", "boil")

	return confPath, nil
}

func NewConfig(path string) (*Config, error) {
	confPath := filepath.Join(path, NameConfigFile)
	cf, err := os.ReadFile(confPath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", confPath, err)
	}

	var conf Config
	if err := json.Unmarshal(cf, &conf); err != nil {
		return nil, fmt.Errorf("unmarshal json: %w", err)
	}

	conf.TemplatesFS = os.DirFS(filepath.Join(path, "templates"))

	return &conf, nil
}
