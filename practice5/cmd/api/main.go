package main

import (
	"log"
	"practice5/internal/app"
	"practice5/internal/handler"
	"practice5/internal/repository"
	"practice5/pkg/modules"
)

func main() {

	db, err := modules.NewDB()

	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewRepository(db)

	handler := handler.NewHandler(repo)

	app.Run(handler)
}
