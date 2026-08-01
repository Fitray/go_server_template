package middleware

import (
	"fmt"
	"runtime/debug"

	"github.com/Fitray/go_server_template/internal/httpx"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Recovery(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if p := recover(); p != nil {
				stack := debug.Stack()
				reqId := c.GetString(RequestConst)

				fields := []zap.Field{
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("request-id", reqId),
					zap.String("stack", string(stack)),
				}

				for _, err := range c.Errors {
					fields = append(fields,
						zap.Error(err.Err),
					)
				}

				logger.Error("PANIC RECOVER", fields...)

				httpx.PanicResponse(
					c,
					fmt.Errorf("%v", p),
				)
			}
		}()

		c.Next()
	}
}
