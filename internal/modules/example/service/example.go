package example_service

func (s *ExampleService) GetHTMLPath() (string, error) {
	return s.exampleStorage.GetHTMLPath()
}
