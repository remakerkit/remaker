package config

import (
	"github.com/remakerkit/remaker/internal/template"
	"github.com/remakerkit/remaker/internal/tui"
)

type Provider interface {
	GetTitle() string
	GetContentPath(content Template) string
	CreateRepository(register *template.Register) (string, string, error)
	PushProject(path string, url string, sshUrl string, branch string) error
}

var ProvidersConfig = map[string]Provider{
	"local":  NewLocalProvider(),
	"gitlab": NewGitlabProvider(),
	"github": NewGithubProvider(),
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
