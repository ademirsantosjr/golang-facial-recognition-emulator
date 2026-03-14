package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

func Latency(latency time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if latency > 0 {
			time.Sleep(latency)
		}
		c.Next()
	}
}
