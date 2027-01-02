package config

import (
	"os"

	"github.com/Yustinia/hypr-port/internal/model"
	"github.com/pelletier/go-toml/v2"
)

func LoadConfig(configPath string) (model.Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return model.Config{}, err
	}

	var cfg model.Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return model.Config{}, err
	}

	return cfg, nil
}
