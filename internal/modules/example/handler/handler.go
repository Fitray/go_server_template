package example_handler

import "context"

type ExampleHandler struct {
	ExampleService ExampleService
}

type ExampleService interface {
	GetHTMLPath(ctx context.Context) (string, error)
}

func NewExampleHandler(
	exampleService ExampleService,
) *ExampleHandler {
	return &ExampleHandler{
		ExampleService: exampleService,
	}
}
