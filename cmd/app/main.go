package main

import (
	"github.com/Fitray/go_server_template/internal/config"
	"github.com/Fitray/go_server_template/internal/logger"
	example_module "github.com/Fitray/go_server_template/internal/modules/example"
	http_server "github.com/Fitray/go_server_template/internal/server/http"
)

func main() {
	projectConfig, err := config.NewProjectConfig()
	if err != nil {
		panic(err)
	}

	exampleHandler := example_module.NewExampleModule(projectConfig)

	loggerConfig, err := config.NewLoggerConfig()
	if err != nil {
		panic(err)
	}

	logger, err := logger.NewLogger(
		loggerConfig,
		projectConfig,
	)
	if err != nil {
		panic(err)
	}
	defer logger.Close()

	httpServer := http_server.NewHttpServer(
		exampleHandler,
		logger,
	)
	httpServer.Run()
}
