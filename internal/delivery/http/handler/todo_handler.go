package handler

import (
	"errors"
	"net/http"
	"todo/internal/delivery/http/middleware"
	domaintodo "todo/internal/domain/todo"
	todousecase "todo/internal/usecase/todo"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	service *todousecase.Service
}

func NewTodoHandler(service *todousecase.Service) *TodoHandler {
	return &TodoHandler{service: service}
}

type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *TodoHandler) Create(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(401, gin.H{"error": "claims not found"})
		return
	}
	claims := claimsVal.(*middleware.Claims)
	t, err := h.service.Create(c.Request.Context(), todousecase.CreateTodoInput{
		UserID:      claims.UserID,
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *TodoHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context())
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *TodoHandler) Get(c *gin.Context) {
	t, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TodoHandler) Update(c *gin.Context) {
	var req updateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	t, err := h.service.Update(c.Request.Context(), todousecase.UpdateTodoInput{
		ID:          c.Param("id"),
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TodoHandler) Complete(c *gin.Context) {
	t, err := h.service.Complete(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TodoHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *TodoHandler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domaintodo.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domaintodo.ErrInvalidTitle), errors.Is(err, domaintodo.ErrAlreadyDone):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
