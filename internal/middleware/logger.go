package middleware

import (
	"fmt"
	"net/http"
	"time"
)

// Logger middleware untuk logging durasi eksekusi request
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Catat waktu mulai
		start := time.Now()

		// Buat custom ResponseWriter untuk capture status code
		lrw := &loggingResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Execute handler berikutnya
		next.ServeHTTP(lrw, r)

		// Hitung durasi
		duration := time.Since(start)

		// Log informasi request
		fmt.Printf("[%s] %s %s - Status: %d - Duration: %v\n",
			start.Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			lrw.statusCode,
			duration,
		)
	})
}

// loggingResponseWriter adalah wrapper untuk http.ResponseWriter
// untuk capture status code
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}
