package server

import (
	"net/http"
	"notes-auth/internal/app"
	"notes-auth/internal/middleware"
	"notes-auth/internal/user"
	"runtime/trace"

	"github.com/gin-gonic/gin"
)

func NewRouter(app *app.App) *gin.Engine {

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", HealthHandler)

	userRepo := user.GetUserRepo(app.DB)
	u_srv := user.GetUserService(userRepo, app.Config.JwtSecret)
	u_handler := user.GetUserHandler(u_srv)

	r.POST("/register", u_handler.RegisterH)
	r.POST("/login", u_handler.LoginH)

	api := r.Group("/api")
	api.Use(middleware.AuthRequired(app.Config.JwtSecret))

	api.GET("/products", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
		"message": "we have all the products",
		"success": true,
	})
	});

	api.GET("/cart", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
		"message": "cart is here",
		"success": true,
	})
	})

	return r

}
