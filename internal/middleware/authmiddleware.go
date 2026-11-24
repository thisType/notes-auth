package middleware

import (
	"fmt"
	"net/http"
	"notes-auth/internal/auth"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	ctxUserIdKey = "auth.userid"
	ctxRoleKey   = "auth.role"
)

func AuthRequired(jwtSecret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		authHeader := strings.TrimSpace(ctx.GetHeader("authorization"))
		if authHeader == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{
					"error": "missing authorization token",
				})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) < 2 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header",
			})
			return
		}

		scheme := strings.TrimSpace(parts[0])
		token := strings.TrimSpace(parts[1])

		if !strings.EqualFold(scheme, "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Bearer scheme required",
			})
			return
		}
		if !strings.EqualFold(token, "") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing token",
			})
			return
		}

		claims, err := ParseToken(token, jwtSecret)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			return
		}

		ctx.Set(ctxRoleKey, claims.Role)
		ctx.Set(ctxUserIdKey, claims.Subject)
		ctx.Next()
	}
}

func ParseToken(token string, secret string) (auth.Claims, error) {
	var claims auth.Claims
	parsed, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return auth.Claims{}, fmt.Errorf("Parsing token failed: %w", err)
	}

	if !parsed.Valid {
		return auth.Claims{}, fmt.Errorf("Invalid token")
	}

	if claims.Subject == "" {
		return auth.Claims{}, fmt.Errorf("No subject")
	}

	return claims, nil

}

func GetUserId(c *gin.Context) (string, bool) {
	res, ok := c.Get(ctxUserIdKey)
	if !ok {
		return "", false
	}
	userId, ok := res.(string)
	return userId, true
}

func GetRole(c *gin.Context) (string, bool) {
	res, ok := c.Get(ctxRoleKey)
	if !ok {
		return "", false
	}
	userId, ok := res.(string)
	return userId, true
}
