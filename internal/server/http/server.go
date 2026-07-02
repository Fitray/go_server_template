package http_server

import (
	"github.com/Fitray/go_server_template/internal/service"
	"github.com/gin-gonic/gin"
)

type HttpServer struct {
	Server  *gin.Engine
	Service *service.Service
}

func NewHttpServer(
	service *service.Service,
) *HttpServer {
	engine := gin.Default()
	server := &HttpServer{
		Server:  engine,
		Service: service,
	}
	server.registerRoutes()
	return server
}

func (s *HttpServer) Run() {
	s.Server.Run(":8080")
}
