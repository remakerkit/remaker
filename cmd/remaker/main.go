package main

import (
	"github.com/remakerkit/remaker/internal/cli"
	"github.com/remakerkit/remaker/internal/tui"
)

func main() {
	remaker := cli.RootCmd()
	if err := remaker.Execute(); err != nil {
		tui.PrintFatal(err.Error())
	}
}
