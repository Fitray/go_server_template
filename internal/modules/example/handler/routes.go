package example_handler

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	router *gin.RouterGroup,
	handler *ExampleHandler,
) {
	router.GET("/", handler.GetHTML)
}
