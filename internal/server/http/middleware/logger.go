package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const LoggerKey = "logger"

func Logger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(LoggerKey, log)

		start := time.Now()

		c.Next()

		duration := time.Since(start)

		reqId := c.GetString(RequestConst)

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", duration),
			zap.String("request-id", reqId),
		}

		for _, err := range c.Errors {
			fields = append(fields,
				zap.Error(err.Err),
			)
		}

		switch {
		case c.Writer.Status() >= 500:
			log.Error("request", fields...)

		case c.Writer.Status() >= 400:
			log.Warn("request", fields...)

		default:
			log.Info("request", fields...)
		}
	}
}

func GetLogger(c *gin.Context) (*zap.Logger, error) {
	val, ok := c.Get(LoggerKey)
	if !ok {
		return nil, fmt.Errorf("failed to get logger")
	}
	logger, ok := val.(*zap.Logger)
	if !ok {
		return nil, fmt.Errorf("invalid logger")
	}
	return logger, nil
}
