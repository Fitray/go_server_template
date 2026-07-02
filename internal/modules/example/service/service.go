package example_service

type ExampleService struct {
	exapmleRepository ExampleRepository
}

type ExampleRepository interface {
	GetHTMLPath() (string, error)
}

func NewExampleService(
	exampleRepository ExampleRepository,
) *ExampleService {
	return &ExampleService{
		exapmleRepository: exampleRepository,
	}
}

func (s *ExampleService) GetHTMLPath() (string, error) {
	return s.exapmleRepository.GetHTMLPath()
}
