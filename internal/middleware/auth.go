package middleware

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"e_comerce/internal/utils"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			utils.ErrorResponse(w, r, http.StatusUnauthorized, "Authorization header is required")
			return
		}

		tokenStr, ok := strings.CutPrefix(authHeader, "Bearer ")
		if !ok {
			utils.ErrorResponse(w, r, http.StatusUnauthorized, "invalid token format")
			return
		}

		token, err := jwt.ParseWithClaims(tokenStr, &model.Claims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, apperror.ErrTokenInvalid
			}

			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				utils.ErrorHandler(w, r, apperror.ErrTokenExpired)
			} else {
				utils.ErrorHandler(w, r, apperror.ErrTokenInvalid)
			}
			return
		}

		if !token.Valid {
			utils.ErrorResponse(w, r, http.StatusUnauthorized, "invalid token")
			return
		}

		claims, ok := token.Claims.(*model.Claims)
		if !ok {
			utils.ErrorHandler(w, r, apperror.ErrTokenInvalid)
			return
		}

		ctx := context.WithValue(r.Context(), utils.UserClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireRole(role ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(utils.UserClaimsKey).(*model.Claims)
			if !ok {
				utils.ErrorHandler(w, r, apperror.ErrUnauthorized)
				return
			}

			if !slices.Contains(role, claims.Role) {
				utils.ErrorHandler(w, r, apperror.ErrForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func Auth(fn http.HandlerFunc) http.Handler {
	var h http.Handler = fn
	return AuthMiddleware(h)
}

func RoleGate(fn http.HandlerFunc, roles ...string) http.Handler {
	var h http.Handler = fn

	if len(roles) > 0 {
		h = RequireRole(roles...)(h)
	}

	return AuthMiddleware(h)
}
