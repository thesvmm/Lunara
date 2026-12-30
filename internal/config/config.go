package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/adtzslowy/Lunara/internal/platform"
)

const CurrentVersion = 2

type Config struct {
	Version int         `json:"version"`
	Proxy   ProxyConfig `json:"proxy"`
}

type ProxyConfig struct {
	Provider string `json:"provider"`
}

func Default() Config {
	return Config{
		Version: CurrentVersion,
		Proxy: ProxyConfig{
			Provider: "caddy",
		},
	}
}

func (c Config) Validate() error {
	if c.Version != CurrentVersion {
		return fmt.Errorf("unsupported version %d, expected %d", c.Version, CurrentVersion)
	}

	if c.Proxy.Provider == "" {
		return errors.New("proxy provider is empty")
	}

	return nil
}

func Load() (Config, error) {
	path, err := platform.ConfigPath()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func Save(cfg Config) error {
	path, err := platform.ConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	data = append(data, '\n')

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

func Exists() bool {
	path, err := platform.ConfigPath()
	if err != nil {
		return false
	}

	_, err = os.Stat(path)

	return err == nil
}
