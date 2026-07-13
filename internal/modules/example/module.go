package example_module

import (
	"github.com/Fitray/go_server_template/internal/config"
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	example_storage "github.com/Fitray/go_server_template/internal/modules/example/repository/storage"
	example_service "github.com/Fitray/go_server_template/internal/modules/example/service"
)

func NewExampleModule(
	projectConfig config.ProjectConfig,
) *example_handler.ExampleHandler {
	exampleRepo := example_storage.NewExampleStorage(projectConfig)
	exampleService := example_service.NewExampleService(exampleRepo)
	exampleHandler := example_handler.NewExampleHandler(exampleService)
	return exampleHandler
}
