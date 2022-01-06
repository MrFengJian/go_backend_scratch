package routers

import (
	users_api "backend_scratch/internal/api/users"
	"backend_scratch/internal/core"
	"backend_scratch/internal/routers/middleware/auth"
	"backend_scratch/internal/routers/middleware/permission"
)

func setUpApi(r *resource) {
	v1 := r.mux.Group("/api/v1")
	{
		// 需要登陆和权限验证
		users := v1.Group("users", core.WrapAuthHandler(auth.CheckAuth), permission.CheckPermission())
		{
			users.DELETE("logout", users_api.Logout())
			users.GET("", users_api.ListUsers())
			users.GET("/info", users_api.CurrentUserInfo())
			users.GET("/:id", users_api.GetUser())
		}

		// 不需要登陆验证
		noAuthUsers := v1.Group("users")
		{
			noAuthUsers.POST("login", users_api.Login())
		}
	}
	return
}
