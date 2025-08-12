package template

import "github.com/lbernardo/remaker/internal/tui"

type CheckParam struct {
	DefaultParam `yaml:",inline"`
}

func (s CheckParam) GetTitle() string { return s.Title }
func (s CheckParam) GetType() string  { return s.Type }
func (s CheckParam) IsRequired() bool { return s.Required }

func (s CheckParam) Render() (string, error) {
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
