package service_example

import "fmt"

type Example struct {
	exampleRepository ExampleRepository
}

func NewExample(exampleRepository ExampleRepository) *Example {
	return &Example{
		exampleRepository: exampleRepository,
	}
}

type ExampleRepository interface {
}

func (e *Example) GetHTML() {
	fmt.Println("test")
}
