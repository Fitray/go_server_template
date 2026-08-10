package http_server

import (
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	"github.com/gin-gonic/gin"
)

func (s *HttpServer) registerRoutes(
	engine *gin.Engine,
) {
	api := engine.Group("/")
	example_handler.RegisterRoutes(api, s.ExampleHandler)
}
