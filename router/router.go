package router

import (
	"chat/server/internal/user"
	"chat/server/internal/ws"

	"github.com/gin-gonic/gin"
)

var r *gin.Engine

func InitRouter(userHandler *user.Handler, wsHandlerHub *ws.Handler) {
	r = gin.Default()

	r.POST("/signup", userHandler.CreateUser)
	r.POST("/login", userHandler.Login)
	r.POST("/logout", userHandler.Logout)

	// websocket routes
	r.POST("/ws/createRoom", wsHandlerHub.CreateRoom)
	r.GET("/ws/joinRoom/:roomId", wsHandlerHub.JoinRoom)
	// получать комнаты
	r.GET("/ws/getRooms", wsHandlerHub.GetRooms)
	// получать клиентов в комнате
	r.GET("/ws/getClients/:roomId", wsHandlerHub.GetClientsInRoom)

}

func Start(addr string) error {
	return r.Run(addr)
}
