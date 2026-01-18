package middleware

import (
    "cinema-booking-api/internal/utils"
    "context"
    "net/http"
    "strings"
)

type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                utils.ErrorResponse(w, http.StatusUnauthorized, "Missing authorization header")
                return
            }

            tokenString := strings.TrimPrefix(authHeader, "Bearer ")
            if tokenString == authHeader {
                utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid authorization format")
                return
            }

            claims, err := utils.ValidateJWT(tokenString, jwtSecret)
            if err != nil {
                utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid or expired token")
                return
            }

            ctx := context.WithValue(r.Context(), UserContextKey, claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func GetUserFromContext(ctx context.Context) (*utils.JWTClaims, bool) {
    claims, ok := ctx.Value(UserContextKey).(*utils.JWTClaims)
    return claims, ok
}
