package main

import (
	"backend_scratch/cmd/app"
	"backend_scratch/cmd/migrate"
	"github.com/spf13/cobra"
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
