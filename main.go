package main

import (
	handler "ServerAppKR2/api"
	_ "ServerAppKR2/docs"
	"ServerAppKR2/utils"
	"fmt"
)

// @title Server App KR2
// @version 1.0
// @BasePath /
// @in header

func main() {
	privateKey, publicKey := utils.GenerateKeyPair(2048)
	handlers := handler.NewHandler(privateKey, publicKey)

	if err := handlers.InitRoutes().Run(fmt.Sprintf(":%v", "8000")); err != nil {
		fmt.Printf("server run error: %w \n", err)
	} else {
		fmt.Print("server run on 8000 port")
	}
}
