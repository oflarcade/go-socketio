package core

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/eminn/go-socketio/middleware"
)

func StartServer() {
	server := gin.Default()
	InitContainer()
	server.Use(middleware.CorsConfigurer())
	server.Use(middleware.HttpRequestLogger())
	RegisterAllRoutes(server)

	server.Run(":5555")
}
