package example_handler

import (
	"github.com/gin-gonic/gin"
)

type ExampleHandler struct {
	ExampleService ExampleService
}

type ExampleService interface {
	GetHTMLPath() (string, error)
}

func NewExampleHandler(
	exampleService ExampleService,
) *ExampleHandler {
	return &ExampleHandler{
		ExampleService: exampleService,
	}
}

func (h *ExampleHandler) GetHTML(c *gin.Context) {
	filePath, err := h.ExampleService.GetHTMLPath()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.File(filePath)
}
