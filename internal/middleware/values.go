package middleware

import (
	"crypto/rand"
	"fmt"

	"blog/internal/sys/app"

	"github.com/gin-gonic/gin"
)

func Values() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 8)
		rand.Read(b)

		v := app.Values{
			TraceID: fmt.Sprintf("%x", b),
		}

		c.Set(string(app.KeyValues), &v)
		c.Next()
	}
}
