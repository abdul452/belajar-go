package handler

import (
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware akan mencatat setiap request yang masuk
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Lanjutkan ke handler yang sebenarnya
		next.ServeHTTP(w, r)

		// Setelah selesai, cetak lognya
		log.Printf(
			"[%s] %s %s %s",
			r.Method,
			r.RequestURI,
			r.RemoteAddr,
			time.Since(start),
		)
	})
}
