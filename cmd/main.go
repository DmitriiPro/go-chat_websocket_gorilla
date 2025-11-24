package main

import (
	"chat/server/db"
	"chat/server/internal/user"
	"chat/server/internal/ws"
	"chat/server/router"
	"log"
)

func main() {
	dbConn, err := db.NewDatabase()

	if err != nil {
		log.Fatalf("could not initialize database connection: %s", err)
	}

	userRepository := user.NewRepository(dbConn.GetDB())
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	// init websocket hub
	wsHub := ws.NewHub()
	wsHandlerHub := ws.NewHandler(wsHub)
	go wsHub.Run()

	// router setup
	router.InitRouter(userHandler, wsHandlerHub)
	router.Start("0.0.0.0:8080")

}

// https://www.youtube.com/watch?v=760GKM7s_5Y&t=1865s
// 18 : 18
