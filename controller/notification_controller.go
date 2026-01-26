package controller

import (
	"net/http"
	"time"

	socketio "github.com/doquangtan/socket.io/v4"
	"github.com/gin-gonic/gin"
	"gitlab.com/eminn/go-socketio/model"
)

type NotificationController interface {
	SendNotification(ctx *gin.Context)
}

type notificationController struct {
	socket *socketio.Io
}

func NewNotificationController(socket *socketio.Io) NotificationController {
	return &notificationController{
		socket: socket,
	}
}

func (controller *notificationController) SendNotification(ctx *gin.Context) {
	var notification model.Notification
	if err := ctx.ShouldBindJSON(&notification); err != nil {
		ctx.JSON(http.StatusBadRequest, model.ErrorResponse{
			TimeStamp: time.Now().Format(time.RFC3339),
			Error:     http.StatusText(http.StatusBadRequest),
			Message:   err.Error(),
			Path:      ctx.Request.RequestURI,
			Code:      http.StatusBadRequest,
		})
		return
	}
	controller.socket.Emit("notification", notification)
	ctx.JSON(http.StatusOK, model.ApiResponse{
		Status:  true,
		Message: "Client notified successfully",
	})
}
