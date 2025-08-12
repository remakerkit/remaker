package cli

import (
	"path/filepath"

	"github.com/lbernardo/remaker/internal/config"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "init default settings",
		RunE: func(cmd *cobra.Command, args []string) error {
			absolutePath, err := filepath.Abs(file)
			if err != nil {
				return err
			}
			cfg := config.MainConfig{
				Config: absolutePath,
			}
			return cfg.Save()
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "set file configure")
	cmd.MarkFlagRequired("file")
	cmd.MarkFlagFilename("file")
	return cmd
}
