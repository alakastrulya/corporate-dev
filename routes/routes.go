// routes/routes.go
package routes

import (
	"midterm/controllers"
	"midterm/middleware"
	"midterm/utils"
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Публичные роуты (без JWT и CSRF)
	router.HandleFunc("/api/csrf-token", middleware.CSRFTokenHandler).Methods("GET", "OPTIONS")

	router.HandleFunc("/metrics", middleware.ExpvarToPrometheus)

	auth := router.PathPrefix("/api/auth").Subrouter()
	auth.HandleFunc("/register", controllers.Register).Methods("POST", "OPTIONS")
	auth.HandleFunc("/login", controllers.Login).Methods("POST", "OPTIONS")

	// Защищённые роуты — с JWT + CSRF
	api := router.PathPrefix("/api").Subrouter()
	api.Use(middleware.JwtAuth)        // проверяем токен
	api.Use(middleware.CSRFMiddleware) // защищаем от CSRF

	// === Привычки пользователя ===
	habits := api.PathPrefix("/habits").Subrouter()
	habits.HandleFunc("", controllers.GetHabits).Methods("GET")
	habits.HandleFunc("", controllers.CreateHabit).Methods("POST")
	habits.HandleFunc("/{id}", controllers.UpdateHabit).Methods("PUT")
	habits.HandleFunc("/{id}", controllers.DeleteHabit).Methods("DELETE")
	habits.HandleFunc("/{id}/complete", controllers.MarkHabitComplete).Methods("POST")

	// === Логи (если нужно) ===
	logs := api.PathPrefix("/logs").Subrouter()
	logs.HandleFunc("", controllers.CreateAdminLog).Methods("POST")

	// === Админка ===
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(middleware.AdminOnly) // только админы

	admin.HandleFunc("/logs", controllers.GetAdminLogs).Methods("GET")
	admin.HandleFunc("/users", controllers.GetAllUsers).Methods("GET")
	admin.HandleFunc("/users/{id}", controllers.GetUserByID).Methods("GET")
	admin.HandleFunc("/users", controllers.CreateUser).Methods("POST")
	admin.HandleFunc("/users/{id}", controllers.UpdateUser).Methods("PUT")
	admin.HandleFunc("/promote/{id}", controllers.PromoteUser).Methods("POST")
	admin.HandleFunc("/users/{id}", controllers.DeleteUser).Methods("DELETE")

	// Метрики (expvar) — публичный доступ
	router.Handle("/debug/vars", http.DefaultServeMux)

	// Лог о готовности роутов
	utils.Logger().Info("routes_initialized", "message", "All routes successfully registered")

	return router
}
