package main

import (
	"github.com/Fitray/go_server_template/internal/config"
	example_module "github.com/Fitray/go_server_template/internal/modules/example"
	http_server "github.com/Fitray/go_server_template/internal/server/http"
)

func main() {
	storageConfig, err := config.NewStorageConfig()
	if err != nil {
		panic(err)
	}

	exampleHandler := example_module.NewExampleModule(storageConfig)

	httpServer := http_server.NewHttpServer(
		exampleHandler,
	)
	httpServer.Run()
}
