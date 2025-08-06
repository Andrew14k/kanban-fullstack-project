package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/emilia-green/kanban-fullstack-project/internal/api/utils"
	"github.com/golang-jwt/jwt"
)

type ContextKey string

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			utils.Unauthorised(w, "Unauthorised: No bearer token")
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil || !token.Valid {
            fmt.Println("Error Auth", err)
			utils.Unauthorised(w, "token is invalid")
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		ctx := context.WithValue(r.Context(), ContextKey("user_id"), int(claims["user_id"].(float64)))
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
