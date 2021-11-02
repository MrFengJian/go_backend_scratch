package app

import (
	"fmt"
	"github.com/spf13/cobra"
)

var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of app skeleton",
	Long:  `app skeleton version`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("app version is v1.0")
	},
}
