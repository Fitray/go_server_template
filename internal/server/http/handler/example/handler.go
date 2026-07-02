package handler_example

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	exampleService ExampleService
}

func NewHandler(service ExampleService) *Handler {
	return &Handler{
		exampleService: service,
	}
}

type ExampleService interface {
	GetHTML()
}

func (h *Handler) GetHTML(c *gin.Context) {
	h.exampleService.GetHTML()
	c.JSON(http.StatusOK,
		gin.H{
			"message": "test",
		},
	)
}
