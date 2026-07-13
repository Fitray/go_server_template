package httpx

import (
	"fmt"

	"github.com/Fitray/go_server_template/internal/server/http/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GetLogger(c *gin.Context) (*zap.Logger, error) {
	val, ok := c.Get(middleware.LoggerKey)
	if !ok {
		return nil, fmt.Errorf("failed to get logger")
	}
	logger, ok := val.(*zap.Logger)
	if !ok {
		return nil, fmt.Errorf("invalid logger")
	}
	return logger, nil
}
