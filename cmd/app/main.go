package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/Fitray/go_server_template/internal/config"
	"github.com/Fitray/go_server_template/internal/logger"
	example_module "github.com/Fitray/go_server_template/internal/modules/example"
	"github.com/Fitray/go_server_template/internal/postgres"
	"github.com/Fitray/go_server_template/internal/redis"
	http_server "github.com/Fitray/go_server_template/internal/server/http"
)

func main() {
	conf, err := config.NewConfig()
	if err != nil {
		panic(fmt.Errorf("failed to get config: %w", err))
	}

	postgresConn, err := postgres.NewConnectionPool(conf.PostgresConfig)
	if err != nil {
		panic(fmt.Errorf("failed to connect to postgres: %w", err))
	}
	defer postgresConn.Close()

	redisClient, err := redis.NewClient(conf.RedisConfig)
	if err != nil {
		panic(fmt.Errorf("failed to connect to redis: %w", err))
	}
	defer redisClient.Close()

	exampleHandler := example_module.NewExampleModule(
		conf.ProjectConfig.ProjectRootPath,
		postgresConn,
		redisClient,
	)

	logger, err := logger.NewLogger(
		conf.LoggerConfig,
		conf.ProjectConfig.ProjectRootPath,
	)
	if err != nil {
		panic(err)
	}
	defer logger.Close()

	httpServer, err := http_server.NewHttpServer(
		exampleHandler,
		logger.Logger(),
		conf.ServerConfig,
		conf.CorsConfig,
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	if err := httpServer.Run(ctx); err != nil {
		logger.Logger().Error(err.Error())
		return
	}
}
