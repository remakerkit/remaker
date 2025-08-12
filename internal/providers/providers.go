package providers

import (
	"github.com/lbernardo/remaker/internal/config"
	"github.com/lbernardo/remaker/internal/tui"
)

type Provider interface {
	GetTitle() string
	GetContentPath(content config.Template) string
}

var ProvidersConfig = map[string]Provider{
	"local": NewLocalProvider(),
}

// GenerateTuiSelectItems generate a list to select provider
func GenerateTuiSelectItem() []tui.SelectItem {
	items := []tui.SelectItem{}
	for name, p := range ProvidersConfig {
		items = append(items, tui.SelectItem{
			Title: p.GetTitle(),
			Value: name,
		})
	}
	return items
}
