package template

import "github.com/lbernardo/remaker/internal/tui"

type StringParam struct {
	DefaultParam `yaml:",inline"`
}

func (s StringParam) GetTitle() string { return s.Title }
func (s StringParam) GetType() string  { return s.Type }
func (s StringParam) IsRequired() bool { return s.Required }

func (s StringParam) Render() (string, error) {
	result, err := tui.NewInput(tui.InputOptions{
		Message: s.GetTitle(),
	})
	return result, err
}
