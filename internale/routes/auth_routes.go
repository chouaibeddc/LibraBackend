// internale/routes/auth_routes.go
//
// ─────────────────────────────────────────────────────────────────────────────
//  LIBRA — Auth Routes
//
//  Public  (no token needed):
//    POST  /api/auth/register
//    POST  /api/auth/login
//
//  Protected  (Bearer token required):
//    POST  /api/auth/logout
//    GET   /api/users/me
//    PUT   /api/users/me
// ─────────────────────────────────────────────────────────────────────────────

package routes

import (
	"github.com/gin-gonic/gin"

	"LibraBackend/internale/controllers"
	"LibraBackend/internale/middleware"
)

// RegisterAuthRoutes attaches all auth and user routes to the Gin engine.
// Call this from main.go after creating the engine.
func RegisterAuthRoutes(r *gin.Engine) {
	// All routes live under /api
	api := r.Group("/api")

	// ── Public auth routes ────────────────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	// ── Protected routes — require valid JWT ──────────────────────────────
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/auth/logout", controllers.Logout)
		protected.GET("/users/me", controllers.Me)
		protected.PUT("/users/me", controllers.UpdateMe)
	}
}
