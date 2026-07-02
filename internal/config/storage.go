package config

import "github.com/kelseyhightower/envconfig"

type StorageConfig struct {
	ProjectRootPath string `envconfig:"PROJECT_ROOT" required:"true"`
}

func NewStorageConfig() (StorageConfig, error) {
	var storageConfig StorageConfig
	if err := envconfig.Process("PROJECT", &storageConfig); err != nil {
		return StorageConfig{}, err
	}
	return storageConfig, nil
}
