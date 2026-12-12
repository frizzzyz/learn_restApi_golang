package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeaders memasang header yang mengurangi risiko sniffing konten,
// framing, dan kebocoran referrer. Nilai produksi HSTS hanya dikirim saat
// aplikasi memang berjalan di balik HTTPS.
func SecurityHeaders(production bool) gin.HandlerFunc {
	const csp = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("Content-Security-Policy", csp)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		header.Set("Cache-Control", "no-store")
		if production {
			header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}
