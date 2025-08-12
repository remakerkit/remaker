package main

import (
	"github.com/lbernardo/remaker/internal/cli"
	"github.com/lbernardo/remaker/internal/tui"
)

func main() {
	remaker := cli.RootCmd()
	if err := remaker.Execute(); err != nil {
		tui.PrintFatal(err.Error())
	}
}
