package example_storage

import (
	"github.com/Fitray/go_server_template/internal/config"
)

type ExampleStorage struct {
	projectConfig config.ProjectConfig
}

func NewExampleStorage(
	projectConfig config.ProjectConfig,
) *ExampleStorage {
	return &ExampleStorage{
		projectConfig: projectConfig,
	}
}
