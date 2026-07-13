package example_storage

import (
	"os"
	"path/filepath"

	app_errors "github.com/Fitray/go_server_template/internal/errors"
)

func (r *ExampleStorage) GetHTMLPath() (string, error) {
	filePath := filepath.Join(
		r.projectConfig.ProjectRootPath,
		"/web/static/example.html",
	)

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", app_errors.NewError(
				app_errors.InternalServerErr, "file does not exist", err,
			)
		}
		return "", app_errors.NewError(
			app_errors.InternalServerErr, "cannot access the file", err,
		)
	}

	if fileInfo.IsDir() {
		return "", app_errors.NewError(
			app_errors.InternalServerErr, "the path is a directory", err,
		)
	}

	return filePath, nil
}
