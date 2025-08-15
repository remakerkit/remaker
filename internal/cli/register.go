package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/remakerkit/remaker/internal/config"
	"github.com/remakerkit/remaker/internal/tui"
	"github.com/spf13/cobra"
)

func registerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register [file]",
		Short: "Register a definition file",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("the file is required")
			}

			info, err := os.Stat(args[0])
			if os.IsNotExist(err) {
				return fmt.Errorf("file not found: %s", args[0])
			}
			if err != nil {
				return fmt.Errorf("failed to validate file: %v", err)
			}
			if info.IsDir() {
				return fmt.Errorf("%s is a dir! We need a file: %v", args[0], err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			absolute, err := filepath.Abs(args[0])
			if err != nil {
				return fmt.Errorf("failed to get absolute path: %v", err)
			}
			if err := os.WriteFile(config.GetHomeConfig(), []byte(absolute), 0755); err != nil {
				return err
			}
			tui.PrintSuccess("registered %v", config.GetHomeConfig())
			return nil
		},
	}
	return cmd
}
