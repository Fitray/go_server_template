package middleware

import "github.com/gin-gonic/gin"

const (
	xFrameOptionsValue      = "DENY"
	contentTypeOptionsValue = "nosniff"
	referrerPolicyValue     = "strict-origin-when-cross-origin"
	permissionsPolicyValue  = "geolocation=(), camera=(), microphone=()"
)

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", xFrameOptionsValue)
		c.Header("X-Content-Type-Options", contentTypeOptionsValue)
		c.Header("Referrer-Policy", referrerPolicyValue)
		c.Header(
			"Permissions-Policy",
			permissionsPolicyValue,
		)

		c.Next()
	}
}
