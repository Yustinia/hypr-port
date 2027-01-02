package config

import (
	"fmt"
	"os"

	"github.com/Yustinia/hypr-port/internal/model"
	"github.com/pelletier/go-toml/v2"
)

func LoadConfig(configPath string) (model.Config, error) {
	// error if file doesn't exist

	data, err := os.ReadFile(configPath)
	if err != nil {
		return model.Config{}, fmt.Errorf("reading %s: %w", configPath, err)
	}

	var cfg model.Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return model.Config{}, fmt.Errorf("unmarshal %s: %w", configPath, err)
	}

	return cfg, nil
}
