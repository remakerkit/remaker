package cli

import (
	"bytes"
	"fmt"

	"github.com/remakerkit/remaker/internal/actions"
	"github.com/remakerkit/remaker/internal/config"
	"github.com/remakerkit/remaker/internal/template"
	"github.com/remakerkit/remaker/internal/tui"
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

			provider, ok := config.ProvidersConfig[templateValue.Provider]
			if !ok {
				return fmt.Errorf("provider not found: %v", templateValue.Provider)
			}

			src := provider.GetContentPath(templateValue)
			tpl, templateContentFile, err := template.ReadTemplate(src)
			if err != nil {
				return fmt.Errorf("failed to read template: %v", err)
			}

			values, err := template.RenderParams(tpl.Parameters)
			if err != nil {
				return fmt.Errorf("failed to render params: %v", err)
			}
			values["name"] = name

			// generate new template values
			bf := new(bytes.Buffer)
			if err := actions.ReplaceValues(templateContentFile, bf, values); err != nil {
				return fmt.Errorf("failed to read template with new values: %v", err)
			}

			tpl, _, err = template.ReadTemplateByContent(bf.Bytes())
			if err != nil {
				return err
			}

			// generate files
			if err := actions.GenerateFiles(name, src, name, values); err != nil {
				return err
			}

			// register repo
			if tpl.Register != nil {
				registerProvider, ok := config.ProvidersConfig[tpl.Register.Provider]
				if !ok {
					return fmt.Errorf("provider %v not found", tpl.Register.Provider)
				}
				projectUrl, sshUrl, err := registerProvider.CreateRepository(tpl.Register)
				if err != nil {
					return fmt.Errorf("failed to create repository: %v", err)
				}
				tui.PrintSuccess("Project created in %v (%v)", projectUrl, sshUrl)
				if err := registerProvider.PushProject(name, projectUrl, sshUrl, tpl.Register.Branch); err != nil {
					return err
				}
				tui.PrintSuccess("Publish source code %v", projectUrl)
			}

			return nil
		},
	}
	cmd.Flags().StringVarP(&templateName, "template", "t", "", "Template name")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Service/Application name")
	return cmd
}
