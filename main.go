package main

import "backend_scratch/cmd/app"

// 注解式声明swagger基础信息

// @title backend scratch based on gin
// @version 0.0.5
// @description example api for backend.
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
func main() {
	app.StartApp()
}
