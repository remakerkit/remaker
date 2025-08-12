package cli

import (
	"github.com/lbernardo/remaker/internal/cli/templates"
	"github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
	cm := &cobra.Command{
		Use:   "remaker",
		Short: "Create services/projects based on templates",
	}
	cm.AddCommand(
		initCmd(),
		templates.TemplatesRootCmd(),
		createcCmd(),
	)
	return cm
}
