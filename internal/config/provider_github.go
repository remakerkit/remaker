package config

import (
	"fmt"
	"os"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/transport/http"
	"github.com/google/go-github/v60/github"
	"github.com/remakerkit/remaker/internal/template"
	"github.com/remakerkit/remaker/internal/tui"
	"golang.org/x/oauth2"
	"context"
)

type GithubProvider struct {
	Token string `yaml:"token"`
}

func NewGithubProvider() *GithubProvider {
	return &GithubProvider{}
}

func (g *GithubProvider) connect() *github.Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: g.Token},
	)
	tc := oauth2.NewClient(ctx, ts)
	return github.NewClient(tc)
}

func (g *GithubProvider) GetTitle() string {
	return "GithubProvider"
}

func (g *GithubProvider) GetContentPath(content Template) string {
	tmpdir, err := os.MkdirTemp("", "*")
	if err != nil {
		tui.PrintFatal("failed to create tempdir: %v", err)
		return ""
	}
	if _, err := git.PlainClone(tmpdir, &git.CloneOptions{
		URL: content.Url,
		Auth: &http.BasicAuth{
			Username: "oauth2",
			Password: g.Token,
		},
	}); err != nil {
		tui.PrintFatal("failed to get content: %v", err)
		return ""
	}
	return tmpdir
}

func (g *GithubProvider) CreateRepository(register *template.Register) (string, string, error) {
	client := g.connect()
	ctx := context.Background()

	// Set repository visibility
	private := true
	if register.RepoVisibility == template.RepoVisibilityPublic {
		private = false
	}

	// Create repository options
	repo := &github.Repository{
		Name:        github.String(register.RepoName),
		Description: github.String(register.Description),
		Private:     github.Bool(private),
	}

	// Check if we need to create in an organization
	var createdRepo *github.Repository
	var resp *github.Response
	var err error

	if register.RepoGroup != "/" && register.RepoGroup != "" {
		// Create repository in an organization
		createdRepo, resp, err = client.Repositories.Create(ctx, register.RepoGroup, repo)
	} else {
		// Create repository for the authenticated user
		createdRepo, resp, err = client.Repositories.Create(ctx, "", repo)
	}

	if err != nil {
		return "", "", fmt.Errorf("failed to create repository: %v (HTTP Status: %d)", err, resp.StatusCode)
	}

	return createdRepo.GetHTMLURL(), createdRepo.GetSSHURL(), nil
}

func (g *GithubProvider) PushProject(path string, url string, sshUrl string, branch string) error {
	var defaultBranch plumbing.ReferenceName = plumbing.Main
	if branch != "" {
		defaultBranch = plumbing.NewBranchReferenceName(branch)
	}

	op, err := git.PlainInit(path, false, git.WithDefaultBranch(defaultBranch))
	if err != nil {
		return fmt.Errorf("failed to open path: %v", err)
	}

	if _, err := op.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{sshUrl},
	}); err != nil {
		return fmt.Errorf("failed to create remote: %v", err)
	}
	if _, err := op.CreateRemote(&config.RemoteConfig{
		Name: "web",
		URLs: []string{url},
	}); err != nil {
		return fmt.Errorf("failed to create remote: %v", err)
	}

	w, err := op.Worktree()
	if err != nil {
		return fmt.Errorf("failed to open worktree: %v", err)
	}

	if _, err := w.Add("."); err != nil {
		return fmt.Errorf("failed to execute git add: %v", err)
	}
	if _, err := w.Commit("initial commit", &git.CommitOptions{}); err != nil {
		return fmt.Errorf("failed to commit: %v", err)
	}

	if err := op.Push(&git.PushOptions{
		RemoteName: "web",
		Auth: &http.BasicAuth{
			Username: "oauth2",
			Password: g.Token,
		},
	}); err != nil {
		return fmt.Errorf("failed to execute git push: %v", err)
	}
	op.DeleteRemote("web")
	return nil
}