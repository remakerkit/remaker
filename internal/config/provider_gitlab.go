package config

import (
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/transport/http"
	"github.com/remakerkit/remaker/internal/template"
	"github.com/remakerkit/remaker/internal/tui"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

type GitlabProvider struct {
	Url   string `yaml:"url"`
	Token string `yaml:"token"`
}

func NewGitlabProvider() *GitlabProvider {
	return &GitlabProvider{}
}

func (g *GitlabProvider) connect() (*gitlab.Client, error) {
	var url gitlab.ClientOptionFunc
	if g.Url != "" {
		var re = regexp.MustCompile(`(?m)https:\/\/[a-z0-9.-]+\/api\/v[0-9]+$`)
		if !re.MatchString(g.Url) {
			return nil, fmt.Errorf("the gitlab url needs to have the api exe version: https://gitlab.owner.com/api/v4")
		}
		url = gitlab.WithBaseURL(g.Url)
	}
	return gitlab.NewClient(g.Token, url)
}

func (g *GitlabProvider) GetTitle() string {
	return "GitlabProvider"
}

func (g *GitlabProvider) GetContentPath(content Template) string {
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

func (g *GitlabProvider) CreateRepository(register *template.Register) (string, string, error) {
	const rootNamespace = "/"
	client, err := g.connect()
	if err != nil {
		return "", "", err
	}

	var visibility gitlab.VisibilityValue = gitlab.PrivateVisibility
	if register.RepoVisibility == template.RepoVisibilityPublic {
		visibility = gitlab.PublicVisibility
	}

	opt := &gitlab.CreateProjectOptions{
		Name:        gitlab.Ptr(register.RepoName),
		Description: gitlab.Ptr(register.Description),
		Visibility:  &visibility,
	}

	if register.RepoGroup != rootNamespace {
		groups, _, err := client.Groups.SearchGroup(register.RepoGroup)
		if err != nil {
			return "", "", fmt.Errorf("group not found: %v", err)
		}
		switch len(groups) {
		case 0:
			return "", "", fmt.Errorf("group %q not found", register.RepoGroup)
		case 1:
			opt.NamespaceID = gitlab.Ptr(groups[0].ID)
		default:
			var items = []tui.SelectItem{}
			for _, g := range groups {
				items = append(items, tui.SelectItem{
					Title: fmt.Sprintf("%v (%v)", g.Name, g.FullPath),
					Value: fmt.Sprintf("%v", g.ID),
				})
			}
			result, err := tui.NewSelect(tui.SelectOptions{
				Message: "Select the group",
				Options: items,
			})
			if err != nil {
				return "", "", err
			}
			v, err := strconv.ParseInt(result, 10, 64)
			if err != nil {
				return "", "", err
			}
			var namespaceId = int(v)
			opt.NamespaceID = gitlab.Ptr(namespaceId)
		}

	}

	project, _, err := client.Projects.CreateProject(opt)
	if err != nil {
		return "", "", err
	}
	return project.WebURL, project.SSHURLToRepo, nil
}

func (g *GitlabProvider) PushProject(path string, url string, sshUrl string, branch string) error {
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
