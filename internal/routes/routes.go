package routes

import (
	"posjree/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, masterHandler *handler.MasterHandler) {
	// Grouping untuk User

	api := r.Group("/api")

	{
		authRoutes := api.Group("/auth")
		{
			authRoutes.POST("/register", authHandler.Register)
			authRoutes.POST("/verify", authHandler.VerifyOTP)
			authRoutes.POST("/login", authHandler.Login) // Kita akan buat ini setelah JWT siap
		}

		userRoutes := api.Group("/users")
		{
			userRoutes.POST("/", userHandler.Register) // Nanti bisa ditambah Middleware Auth
			// userRoutes.GET("/", userHandler.ListUsers)
			// userRoutes.GET("/:id", userHandler.GetUser)
			// userRoutes.PUT("/:id", userHandler.UpdateUser) // Nanti bisa ditambah Middleware Auth
		}

		masterRoutes := api.Group("/master")
		{
			masterRoutes.GET("/business-types", masterHandler.GetBusinessTypes)
			masterRoutes.GET("/locations/search", masterHandler.SearchLocations)
		}
	}

}
