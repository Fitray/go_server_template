package main

import (
	http_server "github.com/Fitray/go_server_template/internal/server/http"
	"github.com/Fitray/go_server_template/internal/service"
)

func main() {
	service := service.NewService()
	server := http_server.NewHttpServer(service)
	server.Run()
}
