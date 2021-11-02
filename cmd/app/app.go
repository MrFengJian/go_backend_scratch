package app

import (
	_ "backend_scratch/app/db"
	"backend_scratch/app/logging"
	"backend_scratch/app/routers"
	"backend_scratch/config"
	"fmt"
	"github.com/spf13/cobra"
)

func StartApp() {
	router := routers.InnitAppRouter()
	appConf := config.GetAppConfig()
	if err := router.Run(fmt.Sprintf("%s:%d", appConf.Http.Address, appConf.Http.Port)); err != nil {
		logging.Logger.Sugar().Fatalf("failed to start app %v", err)
	}
}

var StartCmd = &cobra.Command{
	Use:   "start",
	Short: "start app skeleton",
	Long:  "start app skeleton",
	Run: func(cmd *cobra.Command, args []string) {
		StartApp()
	},
}
