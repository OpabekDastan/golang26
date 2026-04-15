package v1

import (
	"net/http"
	"practice7/internal/entity"
	"practice7/internal/usecase/repo"
	"practice7/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	Repo *repo.UserRepo
}

func RegisterRoutes(r *gin.Engine, repo *repo.UserRepo) {
	h := &UserHandler{Repo: repo}
	v1 := r.Group("/users")

	v1.Use(utils.RateLimitMiddleware(10)) // Ограничение: 10 запросов в минуту
	{
		v1.POST("/", h.Register)
		v1.POST("/login", h.Login)

		protected := v1.Group("/")
		protected.Use(utils.JWTAuthMiddleware())
		{
			protected.GET("/me", h.GetMe) // ЗАДАЧА 1

			admin := protected.Group("/")
			admin.Use(utils.RoleMiddleware("admin")) // ЗАДАЧА 2
			{
				admin.PATCH("/promote/:id", h.Promote)
			}
		}
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var dto entity.CreateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, _ := utils.HashPassword(dto.Password)

	role := dto.Role
	if role == "" {
		role = "user"
	}

	user := entity.User{
		ID:       uuid.New(), // Генерируем UUID сразу
		Username: dto.Username,
		Email:    dto.Email,
		Password: hash,
		Role:     role,
	}

	if err := h.Repo.CreateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User created", "user": user})
}

func (h *UserHandler) Login(c *gin.Context) {
	var dto entity.LoginUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.Repo.GetByUsername(dto.Username)
	if err != nil || !utils.CheckPassword(user.Password, dto.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	token, _ := utils.GenerateJWT(user.ID, user.Role)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *UserHandler) GetMe(c *gin.Context) {
	uid, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	user, err := h.Repo.GetByID(uid.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

func (h *UserHandler) Promote(c *gin.Context) {
	targetID := c.Param("id")
	if err := h.Repo.UpdateRole(targetID, "admin"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to promote user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User promoted successfully to admin"})
}
