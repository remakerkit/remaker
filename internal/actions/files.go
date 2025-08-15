package actions

import (
	"os"
	"path"
	"path/filepath"

	"github.com/remakerkit/remaker/internal/template"
	"github.com/remakerkit/remaker/internal/tui"
)

func GenerateFiles(projectName string, srcPath string, dstPath string, values map[string]string) error {
	os.RemoveAll(path.Join(srcPath, ".git"))
	os.MkdirAll(projectName, 0755)
	if err := filepath.Walk(srcPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if path == srcPath {
			return nil
		}

		if info.Name() == template.TemplateDefinitionFile {
			return nil
		}

		relPath, err := filepath.Rel(srcPath, path)
		if err != nil {
			return err
		}

		destPath := filepath.Join(dstPath, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		destFile, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer destFile.Close()
		if err := ReplaceValues(content, destFile, values); err != nil {
			return err
		}
		tui.PrintSuccess("created %v", destPath)
		return err
	}); err != nil {
		return err
	}
	return nil

}
