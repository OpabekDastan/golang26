package app

import (
	"practice5/internal/handler"

	"github.com/gin-gonic/gin"
)

func Run(handler *handler.Handler) {

	r := gin.Default()

	r.GET("/users", handler.GetUsers)

	r.Run(":8080")
}
