package http_server

import (
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	Server         *gin.Engine
	ExampleHandler *example_handler.ExampleHandler
}

func NewHttpServer(
	exampleHandler *example_handler.ExampleHandler,
) *HttpServer {
	engine := gin.Default()
	server := &HttpServer{
		Server:         engine,
		ExampleHandler: exampleHandler,
	}
	server.registerRoutes()
	return server
}

func (s *HttpServer) Run() {
	s.Server.Run(":8080")
}
