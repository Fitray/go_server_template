package config

import "github.com/kelseyhightower/envconfig"

type ProjectConfig struct {
	ProjectRootPath string `envconfig:"ROOT" required:"true"`
}

func NewProjectConfig() (ProjectConfig, error) {
	var projectConfig ProjectConfig
	if err := envconfig.Process("PROJECT", &projectConfig); err != nil {
		return ProjectConfig{}, err
	}
	return projectConfig, nil
}
