package config

import "time"

type CorsConfig struct {
	AllowOrigins     []string      `envconfig:"ALLOW_ORIGINS" required:"true"`
	AllowMethods     []string      `envconfig:"ALLOW_METHODS" required:"true"`
	AllowHeaders     []string      `envconfig:"ALLOW_HEADERS" required:"true"`
	ExposeHeaders    []string      `envconfig:"EXPOSE_HEADERS" required:"true"`
	AllowCredentials bool          `envconfig:"ALLOW_CREDENTIALS" required:"true"`
	MaxAge           time.Duration `envconfig:"MAX_AGE" required:"true"`
}
