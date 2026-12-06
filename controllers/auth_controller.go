package controllers

import (
	"encoding/json"
	"midterm/config"
	"midterm/models"
	"midterm/utils"
	"midterm/validation"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var input RegisterInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.LogError("register_invalid_json", "error", err)
		utils.Error(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := validation.ValidateStruct(input); err != nil {
		utils.LogWarning("register_validation_failed", "errors", err.Error())
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// Проверка существования
	var exists int64
	config.DB.Model(&models.User{}).Where("username = ?", input.Username).Count(&exists)
	if exists > 0 {
		utils.LogWarning("register_username_exists", "username", input.Username, "ip", r.RemoteAddr)
		utils.Error(w, http.StatusBadRequest, "Username already exists")
		return
	}

	config.DB.Model(&models.User{}).Where("email = ?", input.Email).Count(&exists)
	if exists > 0 {
		utils.LogWarning("register_email_exists", "email", input.Email, "ip", r.RemoteAddr)
		utils.Error(w, http.StatusBadRequest, "Email already exists")
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.LogError("register_db_error", "error", err)
		utils.Error(w, http.StatusInternalServerError, "Error creating user")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.LogError("register_token_error", "user_id", user.ID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Error generating token")
		return
	}

	// АУДИТ: успешная регистрация
	utils.LogLoginSuccess(user.ID, user.Username, r.RemoteAddr)
	// Также используем старую функцию (если ты хочешь в БД)
	utils.ActionLog(user.ID, user.Username, "register", "New user registered")

	w.Header().Set("Content-Type", "application/json")
	utils.Success(w, map[string]interface{}{
		"message": "User registered successfully",
		"token":   token,
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var input LoginInput
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.LogWarning("login_invalid_json", "ip", r.RemoteAddr, "error", err)
		utils.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validation.ValidateStruct(input); err != nil {
		utils.LogWarning("login_validation_failed", "email", input.Email, "errors", err)
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		utils.LogLoginFailure(input.Email, r.RemoteAddr, "user_not_found")
		utils.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		utils.LogLoginFailure(input.Email, r.RemoteAddr, "invalid_password")
		utils.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.LogError("login_token_generation_failed", "user_id", user.ID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Server error")
		return
	}

	// АУДИТ: успешный вход
	utils.LogLoginSuccess(user.ID, user.Username, r.RemoteAddr)
	utils.ActionLog(user.ID, user.Username, "login", "User logged in")

	utils.Success(w, map[string]interface{}{
		"message": "Login successful",
		"token":   token,
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}
