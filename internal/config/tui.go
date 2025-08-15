package config

import "github.com/remakerkit/remaker/internal/tui"

func (c *Config) GetTemplatesTui() (string, error) {
	items := []tui.SelectItem{}
	for n, _ := range c.Templates {
		items = append(items, tui.SelectItem{
			Title: n,
			Value: n,
		})
	}
	return tui.NewSelect(tui.SelectOptions{
		Message: "Select template",
		Options: items,
	})
}
