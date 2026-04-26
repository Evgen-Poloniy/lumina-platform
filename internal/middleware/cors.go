package middleware

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (m *Middleware) CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", m.corsConfig.AllowedOrigin)
		c.Header("Access-Control-Allow-Credentials", strconv.FormatBool(m.corsConfig.AllowCredentials))
		c.Header("Access-Control-Allow-Headers", strings.Join(m.corsConfig.AllowedHeaders, ", "))
		c.Header("Access-Control-Allow-Methods", strings.Join(m.corsConfig.AllowedMethods, ", "))
		c.Header("Access-Control-Max-Age", strconv.Itoa(int(m.corsConfig.MaxAge.Seconds())))

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
