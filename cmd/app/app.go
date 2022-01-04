package app

import (
	"backend_scratch/config"
	"backend_scratch/internal/db"
	_ "backend_scratch/internal/db"
	"backend_scratch/internal/routers"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/shutdown"
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"net/http"
	"time"
)

func StartApp() {
	appConf := config.GetAppConfig()
	logger := logging.Logger
	defer func() {
		logger.Sync()
	}()
	s, err := routers.NewHTTPServer(logger)
	if err != nil {
		panic(err)
	}
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", appConf.Http.Address, appConf.Http.Port),
		Handler: s.Mux,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("http server startup err", zap.Error(err))
		}
	}()

	// 优雅关闭
	shutdown.NewHook().Close(
		// 关闭 http server
		func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
			defer cancel()

			if err := server.Shutdown(ctx); err != nil {
				logger.Error("server shutdown err", zap.Error(err))
			}
		},

		// 关闭 db
		func() {
			if err := db.Close(); err != nil {
				logger.Error("db close err", zap.Error(err))
			}
		},
	)
}

var StartCmd = &cobra.Command{
	Use:   "start",
	Short: "start backend scratch",
	Long:  "start backend scratch",
	Run: func(cmd *cobra.Command, args []string) {
		StartApp()
	},
}
