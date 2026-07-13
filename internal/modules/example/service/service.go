package example_service

type ExampleService struct {
	exampleStorage ExampleStorage
}

type ExampleStorage interface {
	GetHTMLPath() (string, error)
}

func NewExampleService(
	exampleStorage ExampleStorage,
) *ExampleService {
	return &ExampleService{
		exampleStorage: exampleStorage,
	}
}
