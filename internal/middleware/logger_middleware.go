package middleware

import (
    "net/http"
    "time"

    "go.uber.org/zap"
)

func LoggerMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Call the next handler
            next.ServeHTTP(w, r)

            // Log request details
            logger.Info("HTTP Request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.String("remote_addr", r.RemoteAddr),
                zap.Duration("duration", time.Since(start)),
            )
        })
    }
}
