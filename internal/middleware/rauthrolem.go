package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetAdminHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, ok := GetRole(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		if strings.EqualFold(role, "admin") {
			ctx.Next()
		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized role",
			})
			return
		}
	}
}
