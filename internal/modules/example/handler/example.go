package example_handler

import (
	"github.com/Fitray/go_server_template/internal/httpx"
	"github.com/Fitray/go_server_template/internal/server/http/middleware"
	"github.com/gin-gonic/gin"
)

func (h *ExampleHandler) GetHTML(c *gin.Context) {
	ctx := c.Request.Context()

	logger, err := middleware.GetLogger(c)
	if err != nil {
		httpx.ErrorResponse(c, err)
		return
	}
	logger.Info("logger testing!!!")

	filePath, err := h.ExampleService.GetHTMLPath(ctx)
	if err != nil {
		httpx.ErrorResponse(c, err)
		return
	}

	c.File(filePath)
}
