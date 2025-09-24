package main

import (
	"CrocsClub/pkg/config"
	"log"

	di "CrocsClub/pkg/di"

	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
		_ "CrocsClub/cmd/api/docs" 

)

// @title Ecommerce API Crocs Club
// @version 1.0
// @description This is an ecommerce server API
// @contact.name API Support
// @securityDefinitions.apikey BearerTokenAuth
// @in header
// @name Authorization
// @host localhost:8080
// @BasePath /api/v1
// @query.collection.format multi

// @title Ecommerce API

func main() {
	config, configErr := config.LoadConfig()
	if configErr != nil {
		log.Fatal("cannot load config: ", configErr)
	}

	server, diErr := di.InitializeAPI(config)

	if diErr != nil {
		log.Fatal("cannot start server: ", diErr)
	} else {
		//server.SetupSwagger()

		server.Start()
	}
}
