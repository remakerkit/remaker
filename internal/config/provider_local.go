package config

import (
	"github.com/remakerkit/remaker/internal/template"
)

type LocalProvider struct {
}

func NewLocalProvider() *LocalProvider {
	return &LocalProvider{}
}

func (l *LocalProvider) GetTitle() string {
	return "LocalProvider"
}

func (l *LocalProvider) GetContentPath(content Template) string {
	return content.Path
}

func (l *LocalProvider) CreateRepository(register *template.Register) (string, string, error) {
	return "", "", nil
}

func (l *LocalProvider) PushProject(path string, url string, sshUrl string, branch string) error {
	return nil
}
