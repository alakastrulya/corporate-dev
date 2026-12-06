package controllers

import (
	"encoding/json"
	"midterm/config"
	"midterm/models"
	"net/http"
	"time"
)

func GetAdminLogs(w http.ResponseWriter, r *http.Request) {
	var logs []models.AdminLog

	err := config.DB.
		Raw(`
            SELECT al.* FROM admin_logs al
            JOIN users u ON u.id = al.user_id
            WHERE u.role = 'user'
            ORDER BY al.created_at DESC
        `).
		Scan(&logs).Error

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func CreateAdminLog(w http.ResponseWriter, r *http.Request) {
	var log models.AdminLog
	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value("user_id").(uint)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var user models.User
	if err := config.DB.Select("username").First(&user, userID).Error; err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	log.UserID = userID
	log.Username = user.Username
	log.Timestamp = time.Now()

	if err := config.DB.Create(&log).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(log)
}
