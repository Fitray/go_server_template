package example_service

import "context"

type ExampleService struct {
	exampleStorage  ExampleStorage
	examplePostgres ExamplePostgres
	exampleRedis    ExampleRedis
}

type ExampleStorage interface {
	GetHTMLPath(ctx context.Context) (string, error)
}

type ExamplePostgres interface{}
type ExampleRedis interface{}

func NewExampleService(
	exampleStorage ExampleStorage,
	examplePostgres ExamplePostgres,
	exampleRedis ExampleRedis,
) *ExampleService {
	return &ExampleService{
		exampleStorage:  exampleStorage,
		examplePostgres: examplePostgres,
		exampleRedis:    exampleRedis,
	}
}
