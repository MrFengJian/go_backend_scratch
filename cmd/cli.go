package main

import (
	"github.com/spf13/cobra"
	"skeleton/cmd/app"
	"skeleton/cmd/migrate"
)

var mainCmd = &cobra.Command{
	Use: "app",
	Run: func(cmd *cobra.Command, args []string) {

	},
}

func main() {
	mainCmd.AddCommand(app.StartCmd)
	mainCmd.AddCommand(app.VersionCmd)
	mainCmd.AddCommand(migrate.MigrateCmd)
}
