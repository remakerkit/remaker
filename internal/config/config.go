package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	file      string
	Providers map[string]any      `yaml:"providers"`
	Templates map[string]Template `yaml:"templates"`
}

type Template struct {
	Provider string `yaml:"provider"`
	Url      string `yaml:"url,omitempty"`
	Path     string `yaml:"path,omitempty"`
}

func ReadInConfig() (*Config, error) {
	mainConfig, err := ReadMainConfig()
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(mainConfig.Config)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, err
	}
	cfg.file = mainConfig.Config
	return &cfg, nil
}

func (c *Config) ToYaml() ([]byte, error) {
	return yaml.Marshal(c)
}

func (c *Config) Save() error {
	content, err := c.ToYaml()
	if err != nil {
		return err
	}
	return os.WriteFile(c.file, content, 0755)
}

func (c *Config) ReadInConfig() error {
	file, err := MainConfigFile()
	if err != nil {
		return err
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(content, c)
}

func (c *Config) AddTemplate(name string, template Template) {
	c.Templates[name] = template
}
