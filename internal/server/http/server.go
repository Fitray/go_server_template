package http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Fitray/go_server_template/internal/config"
	example_handler "github.com/Fitray/go_server_template/internal/modules/example/handler"
	"github.com/Fitray/go_server_template/internal/server/http/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type HttpServer struct {
	Server         *http.Server
	ExampleHandler *example_handler.ExampleHandler
	Logger         *zap.Logger
}

func NewHttpServer(
	exampleHandler *example_handler.ExampleHandler,
	logger *zap.Logger,
	serverConf config.ServerConfig,
	corsConfig config.CorsConfig,
) (*HttpServer, error) {
	engine := gin.New()
	engine.Use(
		middleware.BodyLimit(serverConf.MaxBodyBytes),
		middleware.SecurityHeaders(),
		middleware.CORS(corsConfig),
		middleware.RequestID(),
		middleware.Logger(logger),
		middleware.Recovery(logger),
		middleware.Timeout(serverConf.RequestTimeout),
	)

	server := &http.Server{
		Addr:              serverConf.Addr,
		Handler:           engine,
		ReadTimeout:       serverConf.ReadTimeout,
		ReadHeaderTimeout: serverConf.ReadHeaderTimeout,
		WriteTimeout:      serverConf.WriteTimeout,
		IdleTimeout:       serverConf.IdleTimeout,
		MaxHeaderBytes:    serverConf.MaxHeaderBytes,
	}

	httpServer := &HttpServer{
		Server:         server,
		ExampleHandler: exampleHandler,
		Logger:         logger,
	}

	httpServer.registerRoutes(engine)

	return httpServer, nil
}

func (s *HttpServer) Run(ctx context.Context) error {
	serverErr := make(chan error, 1)

	go func() {
		s.Logger.Info(
			fmt.Sprintf("Starting the server on %s", s.Server.Addr),
		)

		if err := s.Server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				serverErr <- err
			}
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := s.Server.Shutdown(shutdownCtx); err != nil {
			s.Server.Close()
			return err
		}

		s.Logger.Info(
			"Server was shutdown",
		)
	case err := <-serverErr:
		return err
	}
	return nil
}
