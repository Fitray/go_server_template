package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestConst = "X-Request-ID"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader(RequestConst)
		if header == "" {
			header = uuid.New().String()
		}

		c.Set(RequestConst, header)
		c.Header(RequestConst, header)
		c.Next()
	}
}
