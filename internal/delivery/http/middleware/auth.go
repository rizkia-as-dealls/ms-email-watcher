package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Sejutacita/ms-email-watcher/internal/delivery/response"
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/apperror"
	"github.com/Sejutacita/ms-email-watcher/internal/pkg/ctxutil"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog"
)

const (
	ClientIDKey  = "client_id"
	CompanyIDKey = "company_id"
)

func AuthMiddleware(logger zerolog.Logger, jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := ctxutil.LoggerWithRequestID(ctx, logger)

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.StandardError(w, r, http.StatusUnauthorized, "Missing Authorization header", "UNAUTHORIZED", nil, "")
				return
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(authHeader, prefix) {
				response.StandardError(w, r, http.StatusUnauthorized, "Invalid Authorization header format", "UNAUTHORIZED", nil, "")
				return
			}

			tokenString := strings.TrimPrefix(authHeader, prefix)

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, apperror.InternalError(fmt.Errorf("unexpected signing method: %v", token.Header["alg"]))
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				log.Warn().Err(err).Msg("Invalid or expired token")
				response.StandardError(w, r, http.StatusUnauthorized, "Invalid or expired token", "UNAUTHORIZED", nil, "")
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				response.StandardError(w, r, http.StatusUnauthorized, "Invalid token claims", "UNAUTHORIZED", nil, "")
				return
			}

			clientID, ok := claims[ClientIDKey].(string)
			if !ok {
				response.StandardError(w, r, http.StatusUnauthorized, "Invalid token: missing client_id", "UNAUTHORIZED", nil, "")
				return
			}

			companyID, ok := claims[CompanyIDKey].(string)
			if !ok {
				response.StandardError(w, r, http.StatusUnauthorized, "Invalid token: missing company_id", "UNAUTHORIZED", nil, "")
				return
			}

			ctx = context.WithValue(ctx, ClientIDKey, clientID)
			ctx = context.WithValue(ctx, CompanyIDKey, companyID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
