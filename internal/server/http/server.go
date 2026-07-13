package http_server

import (
	"github.com/Fitray/go_server_template/internal/logger"
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	"github.com/Fitray/go_server_template/internal/server/http/middleware"
	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	Server         *gin.Engine
	ExampleHandler *example_handler.ExampleHandler
	Logger         *logger.Logger
}

func NewHttpServer(
	exampleHandler *example_handler.ExampleHandler,
	logger *logger.Logger,
) *HttpServer {
	engine := gin.New()
	server := &HttpServer{
		Server:         engine,
		ExampleHandler: exampleHandler,
		Logger:         logger,
	}
	engine.Use(
		middleware.Logger(logger.Zap()),
		gin.Recovery(),
	)
	server.registerRoutes()
	return server
}

func (s *HttpServer) Run() {
	s.Server.Run(":8080")
}
