package template

import (
	"github.com/charmbracelet/huh"
)

type StringParam struct {
	DefaultParam `yaml:",inline"`
	Default      string `yaml:"default"`
}

func (s StringParam) GetTitle() string { return s.Title }
func (s StringParam) GetName() string  { return s.Name }
func (s StringParam) GetType() string  { return s.Type }
func (s StringParam) IsRequired() bool { return s.Required }

func (s StringParam) Render(key string) huh.Field {
	return huh.NewText().Title(s.GetTitle()).Placeholder(s.Default).Key(key)
}
