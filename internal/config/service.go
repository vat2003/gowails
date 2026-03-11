package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Service struct {
	configPath string
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Init() {
	configDir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(configDir) == "" {
		configDir = "."
	}

	appDir := filepath.Join(configDir, "YTTranslator")
	_ = os.MkdirAll(appDir, 0755)
	s.configPath = filepath.Join(appDir, "config.json")
}

func (s *Service) Get() AppConfig {
	empty := DefaultConfig()

	if strings.TrimSpace(s.configPath) == "" {
		return empty
	}

	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return empty
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return empty
	}

	if cfg.APIKeys == nil {
		cfg.APIKeys = []APIKeyEntry{}
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = empty.Model
	}

	return cfg
}

func (s *Service) Save(cfg AppConfig) error {
	if strings.TrimSpace(s.configPath) == "" {
		return errors.New("config path is not initialized")
	}

	if cfg.APIKeys == nil {
		cfg.APIKeys = []APIKeyEntry{}
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = DefaultConfig().Model
	}

	if err := os.MkdirAll(filepath.Dir(s.configPath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.configPath, data, 0600)
}
