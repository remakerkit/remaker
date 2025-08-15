package template

type RepoVisibility string

const (
	RepoVisibilityPublic  RepoVisibility = "public"
	RepoVisibilityPrivate RepoVisibility = "private"
)

type Register struct {
	Provider       string         `yaml:"provider"`
	RepoGroup      string         `yaml:"repoGroup"`
	RepoName       string         `yaml:"repoName"`
	RepoVisibility RepoVisibility `yaml:"repoVisibility"`
	Description    string         `yaml:"description"`
	Branch         string         `yaml:"branch"`
}
