package http_server

import handler_example "github.com/Fitray/go_server_template/internal/server/http/handler/example"

func (s *HttpServer) registerRoutes() {
	api := s.Server.Group("/")
	handler_example.RegisterRoutes(api, s.Service.Example)
}
