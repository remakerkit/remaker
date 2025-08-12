package templates

import (
	"fmt"

	"github.com/lbernardo/remaker/internal/config"
	"github.com/spf13/cobra"
)

func listCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "list templates",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.ReadInConfig()
			if err != nil {
				return err
			}
			for name, v := range cfg.Templates {
				from := v.Url
				if from == "" {
					from = v.Path
				}
				fmt.Printf("➡️  %v  %v\n", name, from)
			}
			return nil

		},
	}
	return cmd
}
