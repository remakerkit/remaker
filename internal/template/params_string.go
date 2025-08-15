package template

import "github.com/remakerkit/remaker/internal/tui"

type StringParam struct {
	DefaultParam `yaml:",inline"`
	Default      string `yaml:"default"`
}

func (s StringParam) GetTitle() string { return s.Title }
func (s StringParam) GetName() string  { return s.Name }
func (s StringParam) GetType() string  { return s.Type }
func (s StringParam) IsRequired() bool { return s.Required }

func (s StringParam) Render() (string, error) {
	result, err := tui.NewInput(tui.InputOptions{
		Message:     s.GetTitle(),
		Placeholder: s.Default,
		Default:     s.Default,
	})
	return result, err
}
