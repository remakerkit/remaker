package providers

import "github.com/lbernardo/remaker/internal/config"

type LocalProvider struct {
}

func NewLocalProvider() *LocalProvider {
	return &LocalProvider{}
}

func (l *LocalProvider) GetTitle() string {
	return "LocalProvider"
}

func (l *LocalProvider) GetContentPath(content config.Template) string {
	return content.Path
}
