package middleware

import (
	"github.com/Fitray/go_server_template/internal/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS(conf config.CorsConfig) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     conf.AllowOrigins,
		AllowMethods:     conf.AllowMethods,
		AllowHeaders:     conf.AllowHeaders,
		ExposeHeaders:    conf.ExposeHeaders,
		AllowCredentials: conf.AllowCredentials,
		MaxAge:           conf.MaxAge,
	})
}
