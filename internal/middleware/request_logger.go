package middleware

import (
	"time"

	"blog/internal/sys/app"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, _ := c.Get(string(app.KeyValues))
		traceID := ""
		if vals, ok := v.(*app.Values); ok {
			traceID = vals.TraceID
		}

		start := time.Now()
		c.Next()

		app.Log.Printf("[%s] %s %s %s %d %v",
			traceID, c.ClientIP(), c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start),
		)
	}
}
