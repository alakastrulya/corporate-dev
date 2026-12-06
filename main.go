package main

import (
	"log"
	"midterm/config"
	"midterm/middleware"
	"midterm/models"
	"midterm/routes"
	"midterm/utils"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	config.ConnectDB()
	utils.InitLogger()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Habit{},
		&models.HabitLog{},
		&models.AdminLog{},
	)

	router := routes.SetupRoutes()

	// === ГЛОБАЛЬНЫЕ MIDDLEWARE (в правильном порядке!) ===
	finalHandler := middleware.CORS( // 1. CORS
		middleware.ExpvarMiddleware( // 2. Метрики
			middleware.LoggingMiddleware( // 3. Логируем ВСЁ
				middleware.RecoveryMiddleware( // 4. Ловим паники
					router,
				),
			),
		),
	)

	utils.Logger().Info("server_starting",
		"port", ":8080",
		"message", "Habit Tracker API is up and running!",
	)

	log.Fatal(http.ListenAndServe(":8080", finalHandler))
}
