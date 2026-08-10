package example_postgres

import (
	"github.com/Fitray/go_server_template/internal/postgres"
)

type ExamplePostgres struct {
	Pool postgres.Pool
}

func NewExamplePostgres(
	pool postgres.Pool,
) *ExamplePostgres {
	return &ExamplePostgres{
		Pool: pool,
	}
}
