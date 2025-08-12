package templates

import "github.com/spf13/cobra"

func TemplatesRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "templates",
		Aliases: []string{"template"},
		Short:   "templates commands",
	}
	cmd.AddCommand(
		registerCmd(),
		listCmd(),
	)
	return cmd
}
