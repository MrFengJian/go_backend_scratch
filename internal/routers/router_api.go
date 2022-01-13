package routers

import (
	roles_api "backend_scratch/internal/api/roles"
	"backend_scratch/internal/api/routes"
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
			users.GET("/:id", users_api.GetUser())
			users.POST("", users_api.CreateUser())
			users.DELETE("/:id", users_api.DeleteUser())
			users.PUT("/admin_reset_pwd", users_api.AdminResetPassword())
			users.PUT("/reset_pwd", users_api.ResetSelfPassword())
		}

		// 不需要权限验证
		usersWithoutPerm := v1.Group("users", core.WrapAuthHandler(auth.CheckAuth))
		{
			usersWithoutPerm.GET("/info", users_api.CurrentUserInfo())
		}

		roles := v1.Group("roles", core.WrapAuthHandler(auth.CheckAuth), permission.CheckPermission())
		{
			roles.GET("", roles_api.ListRoles())
			roles.PUT("/:id/permissions", roles_api.AddRolePerm())
			roles.GET("/:id", roles_api.GetRole())
			roles.DELETE("/:id", roles_api.DeleteRole())
			roles.POST("", roles_api.CreateRole())
		}

		routesApi := v1.Group("routes", core.WrapAuthHandler(auth.CheckAuth), permission.CheckPermission())
		{
			routesApi.GET("", routes.ListApis())
		}

		// 不需要登陆验证
		noAuthUsers := v1.Group("users")
		{
			noAuthUsers.POST("login", users_api.Login())
		}
	}
	return
}
