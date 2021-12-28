package routers

import (
	"backend_scratch/config"
	"backend_scratch/docs"
	users_api "backend_scratch/internal/api/users"
	"backend_scratch/internal/vars"
	"backend_scratch/pkg/middleware/auth"
	"backend_scratch/pkg/middleware/err_handle"
	"backend_scratch/pkg/middleware/header"
	"fmt"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
	"io"
	"os"
	"path/filepath"
)

var router *gin.Engine

func init() {
	// programatically set swagger info
	docs.SwaggerInfo.Title = "backend scratch base on gin"
	docs.SwaggerInfo.Description = "example api for backend."
	docs.SwaggerInfo.Version = "1.0"
	appConfig := config.GetAppConfig()
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", appConfig.Http.Address,
		appConfig.Http.Port)
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{"http"}
}

func InnitAppRouter() *gin.Engine {
	appConfig := config.GetAppConfig()

	if appConfig.AppDebug {
		// 调试模式，开启 pprof 包，便于开发阶段分析程序性能
		router = gin.Default()
		pprof.Register(router)
	} else {
		// 防止颜色字符产生文件乱码
		gin.DisableConsoleColor()
		// 输出访问日志到文件
		f, _ := os.Create(filepath.Join(vars.BasePath, appConfig.Logging.AccessLog))
		gin.DefaultWriter = io.MultiWriter(f)
		gin.SetMode(gin.ReleaseMode)
		router = gin.Default()
	}

	// 异常捕获
	router.Use(err_handle.ErrorHandle)

	// 中间件设置
	router.Use(header.Options)

	//处理静态资源（不建议gin框架处理静态资源，参见 Public/readme.md 说明 ）
	router.Static("/public", "./public")     //  定义静态资源路由与实际目录映射关系
	router.Static("/resource", "./resource") //  定义静态资源路由与实际目录映射关系

	v1 := router.Group("/api/v1")
	{
		// 用户相关接口
		users := v1.Group("users")
		users.Use(auth.CheckAuth())
		{
			users.DELETE("logout", users_api.Logout)
			users.GET("", users_api.ListUsers)
			users.GET("/info", users_api.CurrentUserInfo)
			users.GET("/:id", users_api.GetUser)
		}

		noAuthUsers := v1.Group("users")
		{
			noAuthUsers.POST("login", users_api.Login)
		}
	}

	// 访问swagger的界面  /swagger/index.html
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
