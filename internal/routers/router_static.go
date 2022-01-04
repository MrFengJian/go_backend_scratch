package routers

import (
	"github.com/gin-gonic/gin"
)

func setupStatic(r *resource) {
	//处理静态资源（不建议gin框架处理静态资源，参见 Public/readme.md 说明 ）
	r.mux.StaticFS("/public", gin.Dir("./public", false)) //  定义静态资源路由与实际目录映射关系
	r.mux.StaticFS("/resource", gin.Dir("./resource", false))
}
