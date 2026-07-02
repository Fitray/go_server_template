package example_module

import (
	"github.com/Fitray/go_server_template/internal/config"
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	example_repository "github.com/Fitray/go_server_template/internal/modules/example/repository"
	example_service "github.com/Fitray/go_server_template/internal/modules/example/service"
)

func NewExampleModule(
	storageConfig config.StorageConfig,
) *example_handler.ExampleHandler {
	exampleRepo := example_repository.NewExampleRepository(storageConfig)
	exampleService := example_service.NewExampleService(exampleRepo)
	exampleHandler := example_handler.NewExampleHandler(exampleService)
	return exampleHandler
}
