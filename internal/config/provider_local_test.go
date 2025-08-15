package config

import (
	"testing"

	"github.com/remakerkit/remaker/internal/template"
)

func TestLocalProviderGetTitle(t *testing.T) {
	provider := NewLocalProvider()
	expected := "LocalProvider"
	actual := provider.GetTitle()

	if actual != expected {
		t.Errorf("Expected title to be %s, got %s", expected, actual)
	}
}

func TestLocalProviderGetContentPath(t *testing.T) {
	provider := NewLocalProvider()
	content := Template{
		Path: "/path/to/template",
	}

	expected := "/path/to/template"
	actual := provider.GetContentPath(content)

	if actual != expected {
		t.Errorf("Expected content path to be %s, got %s", expected, actual)
	}
}

func TestLocalProviderCreateRepository(t *testing.T) {
	provider := NewLocalProvider()
	register := &template.Register{
		Provider:       "local",
		RepoGroup:      "/",
		RepoName:       "test-repo",
		RepoVisibility: template.RepoVisibilityPrivate,
		Description:    "Test repository",
		Branch:         "main",
	}

	htmlURL, sshURL, err := provider.CreateRepository(register)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if htmlURL != "" {
		t.Errorf("Expected empty HTML URL, got %s", htmlURL)
	}

	if sshURL != "" {
		t.Errorf("Expected empty SSH URL, got %s", sshURL)
	}
}

func TestLocalProviderPushProject(t *testing.T) {
	provider := NewLocalProvider()

	err := provider.PushProject("/path/to/project", "https://example.com/repo", "git@example.com:repo.git", "main")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}