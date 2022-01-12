package routers

import (
	"backend_scratch/config"
	"backend_scratch/docs"
	"backend_scratch/internal/alert"
	"backend_scratch/internal/api/routes"
	"backend_scratch/internal/core"
	"backend_scratch/internal/metrics"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

type resource struct {
	mux core.Mux
}

var router *gin.Engine

func init() {
	// programatically set swagger info
	docs.SwaggerInfo.Title = "backend scratch base on gin"
	docs.SwaggerInfo.Description = "example api for backend."
	docs.SwaggerInfo.Version = "1.0"
	appConfig := config.GetAppConfig()
	host := appConfig.Http.Address
	if host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", host,
		appConfig.Http.Port)
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{"http"}
}

type Server struct {
	Mux core.Mux
}

func NewHTTPServer(logger *zap.Logger) (*Server, error) {
	if logger == nil {
		return nil, errors.New("logger required")
	}

	r := new(resource)
	opts := []core.Option{
		core.WithEnableCors(),
		core.WithEnableRate(),
		core.WithAlertNotify(alert.NotifyHandler(logger)),
		core.WithRecordMetrics(metrics.RecordHandler(logger)),
	}

	appConfig := config.GetAppConfig()
	if !appConfig.Prometheus {
		opts = append(opts, core.WithDisablePrometheus())
	}
	if !appConfig.AppDebug {
		opts = append(opts, core.WithDisableSwagger())
	}
	mux, err := core.New(logger, opts...)

	if err != nil {
		panic(err)
	}

	r.mux = mux

	setUpApi(r)

	// 注册路由到api查询服务
	routes.RegisterRoutes(r.mux.Routes())

	setupStatic(r)

	s := new(Server)
	s.Mux = mux
	return s, nil
}
