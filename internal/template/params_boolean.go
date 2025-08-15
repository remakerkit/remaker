package template

import (
	"github.com/remakerkit/remaker/internal/tui"
)

type BooleanParam struct {
	DefaultParam `yaml:",inline"`
}

func (s BooleanParam) GetTitle() string { return s.Title }
func (s BooleanParam) GetName() string  { return s.Name }
func (s BooleanParam) GetType() string  { return s.Type }
func (s BooleanParam) IsRequired() bool { return s.Required }

func (s BooleanParam) Render() (string, error) {
	result, err := tui.NewSelect(tui.SelectOptions{
		Message: s.GetTitle(),
		Options: []tui.SelectItem{
			{
				Title: "Y",
				Value: "true",
			},
			{
				Title: "N",
				Value: "false",
			},
		},
	})
	return result, err
}
