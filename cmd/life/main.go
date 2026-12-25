package main

import (
	"github.com/ruipreis/life-cli/integrations/auchan"
	"github.com/ruipreis/life-cli/integrations/cookidoo"
	"github.com/ruipreis/life-cli/integrations/regibox"
	"github.com/ruipreis/life-cli/internal/cli"
	"github.com/ruipreis/life-cli/skills"
	"github.com/spf13/cobra"
	"os"
)

func main() {
	root := newRoot()
	if err := root.Execute(); err != nil {
		cli.Error(os.Stderr, err)
		os.Exit(1)
	}
}

func newRoot() *cobra.Command {
	return cli.Root(cookidoo.Command(), auchan.Command(), regibox.Command(), skills.Command())
}
