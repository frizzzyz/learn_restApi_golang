package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/response"
)

// BodyLimit menolak request body yang terlalu besar sebelum handler membaca
// isinya. MVP hanya menerima JSON, jadi 1 MB sudah longgar.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			response.Fail(c, http.StatusRequestEntityTooLarge, "payload terlalu besar")
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
