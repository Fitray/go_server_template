package example_redis

import "github.com/Fitray/go_server_template/internal/redis"

type ExampleRedis struct {
	Redis redis.Redis
}

func NewExampleRedis(
	redis redis.Redis,
) *ExampleRedis {
	return &ExampleRedis{
		Redis: redis,
	}
}
