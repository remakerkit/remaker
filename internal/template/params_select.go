package template

import "github.com/remakerkit/remaker/internal/tui"

type SelectParam struct {
	DefaultParam `yaml:",inline"`
	Options      []Option `yaml:"options"`
}

func (s SelectParam) GetTitle() string { return s.Title }
func (s SelectParam) GetName() string  { return s.Name }
func (s SelectParam) GetType() string  { return s.Type }
func (s SelectParam) IsRequired() bool { return s.Required }
func (s SelectParam) Render() (string, error) {
	var items = []tui.SelectItem{}
	for _, o := range s.Options {
		items = append(items, tui.SelectItem{
			Title: o.Title,
			Value: o.Value,
		})
	}
	return tui.NewSelect(
		tui.SelectOptions{
			Message: s.GetTitle(),
			Options: items,
		},
	)

}

type Option struct {
	Title string `yaml:"title"`
	Value string `yaml:"value"`
}
