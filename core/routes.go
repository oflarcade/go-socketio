package core

import "github.com/gin-gonic/gin"

func RegisterAllRoutes(engine *gin.Engine) {
	registerSocketIO(engine)
	registerStationRoutes(engine)
	registerNotificationRoutes(engine)
}

func registerSocketIO(engine *gin.Engine) {
	engine.GET("/socket.io/", gin.WrapH(SocketIO.HttpHandler()))
}

func registerStationRoutes(engine *gin.Engine) {
	group := engine.Group("/stations")
	group.PUT("/broadcast", StationController.BroadcastStationData)
}

func registerNotificationRoutes(engine *gin.Engine) {
	group := engine.Group("/notifications")
	group.PUT("/send", NotificationController.SendNotification)
}
