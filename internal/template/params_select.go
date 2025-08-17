package template

import (
	"github.com/charmbracelet/huh"
)

type SelectParam struct {
	DefaultParam `yaml:",inline"`
	Options      []Option `yaml:"options"`
}

func (s SelectParam) GetTitle() string { return s.Title }
func (s SelectParam) GetName() string  { return s.Name }
func (s SelectParam) GetType() string  { return s.Type }
func (s SelectParam) IsRequired() bool { return s.Required }
func (s SelectParam) Render(key string) huh.Field {
	var options = []huh.Option[string]{}
	for _, o := range s.Options {
		options = append(options, huh.NewOption(o.Title, o.Value))
	}
	return huh.NewSelect[string]().
		Title(s.GetTitle()).Options(
		options...,
	).Key(key)
}

type Option struct {
	Title string `yaml:"title"`
	Value string `yaml:"value"`
}
