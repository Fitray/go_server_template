package example_repository

import (
	"path/filepath"

	"github.com/Fitray/go_server_template/internal/config"
)

type ExampleRepository struct {
	storageConfig config.StorageConfig
}

func NewExampleRepository(
	storageConfig config.StorageConfig,
) *ExampleRepository {
	return &ExampleRepository{
		storageConfig: storageConfig,
	}
}

func (r *ExampleRepository) GetHTMLPath() (string, error) {
	filePath := filepath.Join(
		r.storageConfig.ProjectRootPath,
		"/web/static/example.html",
	)
	return filePath, nil
}
