package cli

import (
	"fmt"

	"github.com/lbernardo/remaker/internal/config"
	"github.com/lbernardo/remaker/internal/providers"
	"github.com/lbernardo/remaker/internal/template"
	"github.com/lbernardo/remaker/internal/tui"
	"github.com/spf13/cobra"
)

func createcCmd() *cobra.Command {
	var templateName string
	var name string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a service/application",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.ReadInConfig()
			if err != nil {
				return err
			}
			if name == "" {
				name, err = tui.NewInput(tui.InputOptions{
					Message: "Set the service/application name",
				})
				if err != nil {
					return err
				}
				if name == "" {
					return fmt.Errorf("name is required")
				}
			}
			if templateName == "" {
				templateName, err = cfg.GetTemplatesTui()
				if err != nil {
					return err
				}
				if templateName == "" {
					return fmt.Errorf("template name is required")
				}
			}

			templateValue, ok := cfg.Templates[templateName]
			if !ok {
				return fmt.Errorf("template not found: %v", templateName)
			}

			providers, ok := providers.ProvidersConfig[templateValue.Provider]
			if !ok {
				return fmt.Errorf("provider not found: %v", templateValue.Provider)
			}

			path := providers.GetContentPath(templateValue)
			tpl, err := template.ReadTemplate(path)
			if err != nil {
				return fmt.Errorf("failed to read template: %v", err)
			}

			values := template.RenderParams(tpl.Parameters)
			values["name"] = name

			return nil
		},
	}
	cmd.Flags().StringVarP(&templateName, "template", "t", "", "Template name")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Service/Application name")
	return cmd
}
