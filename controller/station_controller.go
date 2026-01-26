package controller

import (
	"net/http"
	"time"

	socketio "github.com/doquangtan/socket.io/v4"
	"github.com/gin-gonic/gin"
	"gitlab.com/eminn/go-socketio/model"
)

type StationController interface {
	BroadcastStationData(context *gin.Context)
}

type stationController struct {
	socket *socketio.Io
}

func NewStationController(socket *socketio.Io) StationController {
	return &stationController{
		socket: socket,
	}
}

func (controller *stationController) BroadcastStationData(ctx *gin.Context) {
	var broadcastData []model.StationData
	if err := ctx.ShouldBindJSON(&broadcastData); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
			TimeStamp: time.Now().Format(time.RFC3339),
			Error:     http.StatusText(http.StatusBadRequest),
			Message:   err.Error(),
			Path:      ctx.Request.RequestURI,
			Code:      http.StatusBadRequest,
		})
		return
	}
	controller.socket.Emit("broadcast-data", broadcastData)
	ctx.JSON(http.StatusOK, model.ApiResponse{
		Status:  true,
		Message: "Data broadcasted successfully",
	})
}
