package config

import (
	"time"
)

type ServerConfig struct {
	Addr              string        `envconfig:"ADDR" required:"true"`
	ReadTimeout       time.Duration `envconfig:"READ_TIMEOUT" required:"true"`
	ReadHeaderTimeout time.Duration `envconfig:"READ_HEADER_TIMEOUT" required:"true"`
	WriteTimeout      time.Duration `envconfig:"WRITE_TIMEOUT" required:"true"`
	IdleTimeout       time.Duration `envconfig:"IDLE_TIMEOUT" required:"true"`
	MaxHeaderBytes    int           `envconfig:"MAX_HEADER_BYTES" required:"true"`
	MaxBodyBytes      int64         `envconfig:"MAX_BODY_BYTES" required:"true"`
	RequestTimeout    time.Duration `envconfig:"REQUEST_TIMEOUT"`
}
