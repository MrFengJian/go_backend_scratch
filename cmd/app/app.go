package app

import (
	"backend_scratch/config"
	_ "backend_scratch/internal/db"
	"backend_scratch/internal/routers"
	"backend_scratch/pkg/logging"
	"fmt"
	"github.com/spf13/cobra"
)

func StartApp() {
	router := routers.InnitAppRouter()
	appConf := config.GetAppConfig()
	if err := router.Run(fmt.Sprintf("%s:%d", appConf.Http.Address, appConf.Http.Port)); err != nil {
		logging.Fatalf("failed to start app %v", err)
	}
}

var StartCmd = &cobra.Command{
	Use:   "start",
	Short: "start backend scratch",
	Long:  "start backend scratch",
	Run: func(cmd *cobra.Command, args []string) {
		StartApp()
	},
}
