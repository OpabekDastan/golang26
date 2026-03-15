package handler

import (
	"net/http"
	"strconv"

	"practice5/internal/repository"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *repository.Repository
}

func NewHandler(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetUsers(c *gin.Context) {

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	name := c.Query("name")
	email := c.Query("email")
	orderBy := c.Query("order_by")

	users, err := h.repo.GetUsers(limit, offset, name, email, orderBy)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *Handler) GetCommonFriends(c *gin.Context) {

	user1, _ := strconv.Atoi(c.Query("user1"))
	user2, _ := strconv.Atoi(c.Query("user2"))

	friends, err := h.repo.GetCommonFriends(user1, user2)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, friends)
}
