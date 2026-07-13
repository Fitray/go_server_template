package config

import "github.com/kelseyhightower/envconfig"

type LoggerConfig struct {
	Level  string `envconfig:"LEVEL" required:"true"`
	Folder string `envconfig:"FOLDER" required:"true"`
	Format string `envconfig:"FORMAT" required:"true"`
}

func NewLoggerConfig() (LoggerConfig, error) {
	var logger LoggerConfig
	if err := envconfig.Process("LOGGER", &logger); err != nil {
		return LoggerConfig{}, nil
	}
	return logger, nil
}
