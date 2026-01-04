package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/project-app-inventory-restapi-golang/database"
	"github.com/project-app-inventory-restapi-golang/handler"
	"github.com/project-app-inventory-restapi-golang/repository"
	"github.com/project-app-inventory-restapi-golang/router"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
)

func main() {
	config, err := utils.ReadConfiguration()
	if err != nil {
		log.Fatal("error read file configration")
	}
	db, err := database.InitDB(config.DB)
	if err != nil {
		panic(err)
	}

	logger, err := utils.InitLogger(config.PathLogging, config.Debug)

	repo := repository.NewRepository(db, logger)
	service := service.NewService(repo, logger)
	handler := handler.NewHandler(service, logger, config)

	r := router.NewRouter(handler, service, logger)

	fmt.Println("server running on port " + config.Port)
	if err := http.ListenAndServe(":"+config.Port, r); err != nil {
		log.Fatal("error server")
	}
}