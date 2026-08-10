package middleware

import (
	"context"
	"time"

	app_errors "github.com/Fitray/go_server_template/internal/errors"
	"github.com/Fitray/go_server_template/internal/httpx"
	"github.com/gin-contrib/timeout"
	"github.com/gin-gonic/gin"
)

func Timeout(timeoutDuration time.Duration) gin.HandlerFunc {
	return timeout.New(
		timeout.WithTimeout(timeoutDuration),
		timeout.WithResponse(func(c *gin.Context) {
			httpx.ErrorResponse(
				c,
				app_errors.NewError(
					app_errors.GatewayTimeout,
					"request timed out",
					context.DeadlineExceeded,
				),
			)
		}),
	)
}
