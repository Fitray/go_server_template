package example_service

import (
	"context"
)

func (s *ExampleService) GetHTMLPath(ctx context.Context) (string, error) {
	return s.exampleStorage.GetHTMLPath(ctx)
}
