package example_module

import (
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	example_postgres "github.com/Fitray/go_server_template/internal/modules/example/repository/postgres"
	example_redis "github.com/Fitray/go_server_template/internal/modules/example/repository/redis"
	example_storage "github.com/Fitray/go_server_template/internal/modules/example/repository/storage"
	example_service "github.com/Fitray/go_server_template/internal/modules/example/service"
	"github.com/Fitray/go_server_template/internal/postgres"
	"github.com/Fitray/go_server_template/internal/redis"
)

func NewExampleModule(
	rootPath string,
	pool postgres.Pool,
	redis redis.Redis,
) *example_handler.ExampleHandler {
	exampleRepo := example_storage.NewExampleStorage(rootPath)
	examplePostgres := example_postgres.NewExamplePostgres(pool)
	exampleRedis := example_redis.NewExampleRedis(redis)
	exampleService := example_service.NewExampleService(
		exampleRepo,
		examplePostgres,
		exampleRedis,
	)
	exampleHandler := example_handler.NewExampleHandler(exampleService)
	return exampleHandler
}
