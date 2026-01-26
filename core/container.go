package core

import (
	socketio "github.com/doquangtan/socket.io/v4"
	"gitlab.com/eminn/go-socketio/controller"
)

var (
	SocketIO               *socketio.Io
	StationController      controller.StationController
	NotificationController controller.NotificationController
)

func InitContainer() {
	SocketIO = socketio.New()
	StationController = controller.NewStationController(SocketIO)
	NotificationController = controller.NewNotificationController(SocketIO)
}
