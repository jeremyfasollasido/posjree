package main

import (
	"log"
	"posjree/internal/db"
	"posjree/internal/handler"
	"posjree/internal/repository"
	"posjree/internal/routes"
	"posjree/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi ke Database
	database := db.InitDB()

	//Repo
	userRepo := repository.NewUserRepository(database)
	companyRepo := repository.NewCompanyRepository(database)

	//Service
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, database)
	notificationService := service.NewNotificationService("TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_FROM_NUMBER", "MAILGUN_API_KEY", "MAILGUN_DOMAIN")
	companyService := service.NewCompanyService(companyRepo, notificationService, authService, database)
	masterService := service.NewMasterService(database)

	//Handler
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService, companyService)
	masterHandler := handler.NewMasterHandler(masterService)

	// Router Initialize
	r := gin.Default()
	routes.SetupRoutes(r, authHandler, userHandler, masterHandler)

	log.Println("Server posjree berjalan di port 8080...")
	r.Run(":8080")
}
