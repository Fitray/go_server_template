package example_handler

type ExampleHandler struct {
	ExampleService ExampleService
}

type ExampleService interface {
	GetHTMLPath() (string, error)
}

func NewExampleHandler(
	exampleService ExampleService,
) *ExampleHandler {
	return &ExampleHandler{
		ExampleService: exampleService,
	}
}
