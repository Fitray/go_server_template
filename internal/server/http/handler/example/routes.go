package handler_example

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	router *gin.RouterGroup,
	service ExampleService,
) {
	handler := NewHandler(service)

	router.GET("/", handler.GetHTML)
}
