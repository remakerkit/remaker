package actions

import (
	"io"

	tt "text/template"
)

func ReplaceValues(content []byte, wr io.Writer, values any) error {
	textTemplate, err := tt.New("remakerTemplate").Delims("{%", "%}").Parse(string(content))
	if err != nil {
		return err
	}
	if err := textTemplate.Execute(wr, values); err != nil {
		return err
	}
	return nil
}
