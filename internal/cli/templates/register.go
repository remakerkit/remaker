package templates

import (
	"fmt"

	"github.com/lbernardo/remaker/internal/config"
	"github.com/lbernardo/remaker/internal/tui"
	"github.com/spf13/cobra"
)

func registerCmd() *cobra.Command {
	var name string
	var url string
	var path string
	cmd := &cobra.Command{
		Use:     "register",
		Aliases: []string{"add"},
		Short:   "register a new template",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.ReadInConfig()
			if err != nil {
				return err
			}
			if name == "" {
				name, err = tui.NewInput(tui.InputOptions{
					Message: "Set the catalog template name",
				})
				if err != nil {
					return err
				}
				if name == "" {
					return fmt.Errorf("name and url are required")
				}
			}
			if url == "" && path == "" {
				return fmt.Errorf("you need set url or path")
			}

			catalog := config.Template{
				Url:  url,
				Path: path,
			}
			cfg.AddTemplate(name, catalog)

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("failed to save catalog")
			}

			tui.PrintSuccess("everything ok here")

			return nil
		},
	}
	cmd.Flags().StringVarP(&name, "name", "n", "", "Template name")
	cmd.Flags().StringVarP(&url, "url", "u", "", "Template url")
	cmd.Flags().StringVarP(&path, "path", "p", "", "Template path")
	return cmd
}
