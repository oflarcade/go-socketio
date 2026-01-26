package core

import (
	socketio "github.com/doquangtan/socket.io/v4"
	"gitlab.com/eminn/go-socketio/controller"
)

var (
	SocketIO          *socketio.Io
	StationController controller.StationController
)

func InitContainer() {
	SocketIO = socketio.New()
	StationController = controller.NewStationController(SocketIO)
}
