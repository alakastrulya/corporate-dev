package controllers

import (
	"encoding/json"
	"midterm/config"
	"midterm/models"
	"midterm/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// GetAllUsers — список всех пользователей (только для админа)
func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	if err := config.DB.Find(&users).Error; err != nil {
		utils.LogError("admin_get_users_failed", "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	// Скрываем пароли (на всякий случай)
	for i := range users {
		users[i].Password = ""
	}

	utils.Success(w, users)
}

// GetUserByID — профиль одного пользователя
func GetUserByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		utils.LogWarning("admin_user_not_found", "target_id", id)
		utils.Error(w, http.StatusNotFound, "User not found")
		return
	}

	user.Password = "" // скрываем хеш
	utils.Success(w, user)
}

// CreateUser — создание пользователя админом (например, для тестов)
func CreateUser(w http.ResponseWriter, r *http.Request) {
	adminID := r.Context().Value("user_id").(uint)

	var input struct {
		Username string `json:"username" validate:"required,min=3,max=20"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8"`
		Role     string `json:"role" validate:"omitempty,oneof=user admin"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if input.Role == "" {
		input.Role = "user"
	}

	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: input.Password, // хешируется в хуке GORM (если есть BeforeCreate)
		Role:     input.Role,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.LogError("admin_create_user_failed", "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	utils.ActionLog(adminID, "admin", "create_user", "Created user: "+user.Username+" (role: "+user.Role+")")
	user.Password = ""
	utils.Success(w, user)
}

// UpdateUser — обновление пользователя админом
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	adminID := r.Context().Value("user_id").(uint)

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "User not found")
		return
	}

	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Запрещаем менять роль последнего админа на "user"
	if role, exists := input["role"]; exists {
		if role == "user" {
			var adminCount int64
			config.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
			if user.Role == "admin" && adminCount <= 1 {
				utils.Error(w, http.StatusForbidden, "Cannot demote the last admin")
				return
			}
		}
	}

	if err := config.DB.Model(&user).Updates(input).Error; err != nil {
		utils.LogError("admin_update_user_failed", "target_id", id, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	utils.ActionLog(adminID, "admin", "update_user", "Updated user ID: "+params["id"])
	user.Password = ""
	utils.Success(w, user)
}

// PromoteUser — уже был, оставляем улучшенную версию
func PromoteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	targetID, _ := strconv.Atoi(params["id"])
	adminID := r.Context().Value("user_id").(uint)

	if uint(targetID) == adminID {
		utils.Error(w, http.StatusBadRequest, "You cannot promote yourself")
		return
	}

	var targetUser models.User
	if err := config.DB.First(&targetUser, targetID).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "User not found")
		return
	}

	if targetUser.Role == "admin" {
		utils.Error(w, http.StatusBadRequest, "User is already an admin")
		return
	}

	oldRole := targetUser.Role
	targetUser.Role = "admin"
	if err := config.DB.Save(&targetUser).Error; err != nil {
		utils.LogError("admin_promote_failed", "target_id", targetID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to promote user")
		return
	}

	utils.ActionLog(adminID, "admin", "promote_user",
		"Promoted '"+targetUser.Username+"' (ID:"+strconv.Itoa(targetID)+") from "+oldRole+" → admin")

	utils.Success(w, map[string]any{
		"message":  "User promoted to admin",
		"username": targetUser.Username,
	})
}

// DeleteUser — уже был, оставляем безопасную версию
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	targetID, _ := strconv.Atoi(params["id"])
	adminID := r.Context().Value("user_id").(uint)

	if uint(targetID) == adminID {
		utils.Error(w, http.StatusBadRequest, "You cannot delete yourself")
		return
	}

	var targetUser models.User
	if err := config.DB.First(&targetUser, targetID).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "User not found")
		return
	}

	if targetUser.Role == "admin" {
		var adminCount int64
		config.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
		if adminCount <= 1 {
			utils.Error(w, http.StatusForbidden, "Cannot delete the last admin")
			return
		}
	}

	username := targetUser.Username
	if err := config.DB.Delete(&targetUser).Error; err != nil {
		utils.LogError("admin_delete_failed", "target_id", targetID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	utils.ActionLog(adminID, "admin", "delete_user", "Deleted user '"+username+"' (ID:"+params["id"]+")")
	utils.Success(w, map[string]string{"message": "User deleted successfully"})
}
