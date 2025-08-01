package middleware

import (
	"contactapi/db"
	"contactapi/model"
	"contactapi/utils"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt"
)

type contextKey string

const userContextKey contextKey = "BrijeshMavani@123"

func validateJWTFromRequest(r *http.Request) (*utils.Claims, error) {
	var tokenStr string

	//  Try Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) == 2 && tokenParts[0] == "Bearer" {
			tokenStr = tokenParts[1]
		} else {
			return nil, fmt.Errorf("unauthorized: invalid token format")
		}
	} else {
		//  Fallback: try cookie
		cookie, err := r.Cookie("token")
		if err != nil {
			if err == http.ErrNoCookie {
				return nil, fmt.Errorf("unauthorized: no token provided")
			}
			return nil, fmt.Errorf("bad request: %v", err)
		}
		tokenStr = cookie.Value
	}

	claims := &utils.Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return utils.JwtKey, nil
	})

	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			return nil, fmt.Errorf("unauthorized: invalid token signature")
		}
		return nil, fmt.Errorf("bad token: %v", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("unauthorized: invalid token")
	}

	return claims, nil
}

func MiddlewareAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := validateJWTFromRequest(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if !claims.IsActive && !claims.IsAdmin {
			http.Error(w, "unauthorized: user is not active", http.StatusUnauthorized)
			return
		}

		authenticatedUser := findUserByID(claims.UserID)
		if authenticatedUser == nil {
			http.Error(w, "unauthorized: user not found", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, authenticatedUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func MiddlewareStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := validateJWTFromRequest(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if claims.IsAdmin {
			http.Error(w, "unauthorized: admin cannot access staff routes", http.StatusUnauthorized)
			return
		}

		if !claims.IsActive {
			http.Error(w, "unauthorized: user is not active", http.StatusUnauthorized)
			return
		}

		authenticatedUser := findUserByID(claims.UserID)
		if authenticatedUser == nil {
			http.Error(w, "unauthorized: user not found", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, authenticatedUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserFromContext(r *http.Request) (*model.User, error) {
	user, ok := r.Context().Value(userContextKey).(*model.User)
	if !ok || user == nil {
		return nil, errors.New("unauthorized: user not found in context")
	}

	if !user.IsActive && !user.IsAdmin {
		return nil, errors.New("unauthorized: user is not active")
	}

	return user, nil
}

func findUserByID(userID int) *model.User {
	var user model.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return nil
	}
	return &user
}
