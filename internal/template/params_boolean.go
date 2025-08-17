package template

import (
	"github.com/charmbracelet/huh"
)

type BooleanParam struct {
	DefaultParam `yaml:",inline"`
}

func (s BooleanParam) GetTitle() string { return s.Title }
func (s BooleanParam) GetName() string  { return s.Name }
func (s BooleanParam) GetType() string  { return s.Type }
func (s BooleanParam) IsRequired() bool { return s.Required }

func (s BooleanParam) Render(key string) huh.Field {
	return huh.NewConfirm().Title(s.GetTitle()).Key(key)
}
