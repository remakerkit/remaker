package config

import (
	"fmt"
	"os"
	"path"

	"github.com/remakerkit/remaker/internal/tui"
	"github.com/logrusorgru/aurora/v4"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Providers map[string]Provider `yaml:"providers"`
	Templates map[string]Template `yaml:"templates"`
}

type Template struct {
	Provider string `yaml:"provider"`
	Url      string `yaml:"url,omitempty"`
	Path     string `yaml:"path,omitempty"`
}

func (c *Config) UnmarshalYAML(value *yaml.Node) error {
	var aux struct {
		Templates map[string]Template  `yaml:"templates"`
		Providers map[string]yaml.Node `yaml:"providers"`
	}
	if err := value.Decode(&aux); err != nil {
		return fmt.Errorf("failed to decode aux: %v", err)
	}
	c.Templates = aux.Templates
	c.Providers = make(map[string]Provider)
	for key, node := range aux.Providers {
		factory, ok := ProvidersConfig[key]
		if !ok {
			return fmt.Errorf("provider %q undefined in ProvidersConfig", key)
		}
		if err := node.Decode(factory); err != nil {
			return fmt.Errorf("failed in decode provider %q: %v", key, err)
		}
		c.Providers[key] = factory
	}
	return nil
}

func GetHomeConfig() string {
	home, err := os.UserHomeDir()
	if err != nil {
		tui.PrintWarning("HOME not found: %v", err)
		return ".remaker-origins"
	}
	return path.Join(home, ".remaker-origins")
}

func ReadInConfig() (*Config, error) {
	register, err := os.ReadFile(GetHomeConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to get config! You need register a config definition with:\n\t%v", aurora.BgRed("remaker register [file]"))
	}
	registerFile := string(register)

	content, err := os.ReadFile(registerFile)
	if err != nil {
		return nil, err
	}
	contentWithEnv := os.ExpandEnv(string(content))
	var cfg Config
	if err := yaml.Unmarshal([]byte(contentWithEnv), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) ToYaml() ([]byte, error) {
	return yaml.Marshal(c)
}

func (c *Config) AddTemplate(name string, template Template) {
	c.Templates[name] = template
}
