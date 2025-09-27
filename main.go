package main

import (
	"context"
	"fmt"
	"miner_game_project/api"
	"miner_game_project/enterprise"
	"net/http"
)

func main() {
	ctx, ctxCancel := context.WithCancel(context.Background())
	enterpriseService := enterprise.NewEnterpriseService()
	go enterpriseService.PassiveIncome(ctx)
	httpHandlers := api.NewHTTPHandlers(ctx, ctxCancel, enterpriseService)
	httpServer := api.NewHTTPServer(httpHandlers)

	fmt.Println("Запускаю HTTP сервер!")
	if err := httpServer.StartServer(); err != nil && err != http.ErrServerClosed {
		fmt.Println("Fail to start HTTP server:", err.Error())
	}

}
