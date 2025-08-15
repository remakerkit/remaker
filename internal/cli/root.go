package cli

import (
	"github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
	cm := &cobra.Command{
		Use:   "remaker",
		Short: "Create services/projects based on templates",
	}
	cm.AddCommand(
		registerCmd(),
		createcCmd(),
	)
	return cm
}
