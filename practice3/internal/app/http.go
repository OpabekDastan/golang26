package app

import (
	"net/http"
	"practice3/internal/repository/_postgres/users"
	"practice3/internal/usecase"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func StartHTTP(db *sqlx.DB) {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		println("Request:", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.Use(func(c *gin.Context) {
		key := c.GetHeader("X-API-KEY")
		if key != "Luffy" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	})
	userRepo := users.NewUserRepo(db)
	userUC := usecase.NewUserUsecase(userRepo)
	//GET ALL users
	r.GET("/users", func(c *gin.Context) {
		allUsers, err := userUC.GetAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, allUsers)
	})
	type createUserRequest struct {
		Name string `json:"name"`
	}
	//CREATING
	r.POST("/users", func(c *gin.Context) {
		var req createUserRequest

		if err := c.BindJSON(&req); err != nil || req.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}

		created, err := userUC.Create(req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, created)
	})
	//BY ID GETTING
	r.GET("/users/:id", func(c *gin.Context) {
		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		u, err := userUC.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		c.JSON(http.StatusOK, u)
	})
	//DELETE ALSO BY ID
	r.DELETE("/users/:id", func(c *gin.Context) {
		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		if err := userUC.DeleteByID(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	})
	//put endpoint krch :)
	r.PUT("/users/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var req createUserRequest
		if err := c.BindJSON(&req); err != nil || req.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}

		updated, err := userUC.Update(id, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, updated)
	})
	_ = r.Run(":8080")
}
