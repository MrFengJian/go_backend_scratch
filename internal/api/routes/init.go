package routes

import "github.com/gin-gonic/gin"

type api struct {
	Url    string `json:"url"`
	Method string `json:"method"`
}

var apis []api

/**
{
        "url": "/swagger/*any",
        "method": "GET"
      },
      {
        "url": "/system/health",
        "method": "GET"
      },
      {
        "url": "/metrics",
        "method": "GET"
      },
*/
var withoutUrls = map[string]bool{
	"/swagger/*any":  true,
	"/system/health": true,
	"/metrics":       true,
}

func RegisterRoutes(allRoutes gin.RoutesInfo) {

	for _, route := range allRoutes {
		if withoutUrls[route.Path] {
			continue
		}
		apis = append(apis, api{
			Url:    route.Path,
			Method: route.Method,
		})
	}
}
