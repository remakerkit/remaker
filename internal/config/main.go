package config

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type MainConfig struct {
	Config string `json:"config" yaml:"config"`
}

func (m *MainConfig) Save() error {
	file, err := MainConfigFile()
	if err != nil {
		return err
	}
	content, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(file, content, 0755)
}

func ReadMainConfig() (*MainConfig, error) {
	file, err := MainConfigFile()
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var cfg MainConfig
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// MainConfigPath returns the main config directory (~/.remaker)
func MainConfigPath() (string, error) {
	if custom := os.Getenv("REMAKER_HOME"); custom != "" {
		return custom, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", errors.New("could not determine home directory")
	}
	return filepath.Join(home, ".remaker"), nil
}

// MainConfigFile returns the main config file (~/.remaker/main.yaml)
func MainConfigFile() (string, error) {
	p, err := MainConfigPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(p, "main.yaml"), nil
}

// CreateMainPath ensures the main config directory exists
func CreateMainPathIfNotExists() error {
	p, err := MainConfigPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(p, 0755)
	}
	return nil
}
