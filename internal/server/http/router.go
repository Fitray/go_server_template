package http_server

import example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"

func (s *HttpServer) registerRoutes() {
	api := s.Server.Group("/")
	example_handler.RegisterRoutes(api, s.ExampleHandler)
}
