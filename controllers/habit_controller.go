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

// GetHabits — получить все привычки текущего пользователя
func GetHabits(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)

	var habits []models.Habit
	if err := config.DB.
		Where("user_id = ?", userID).
		Preload("Logs").
		Find(&habits).Error; err != nil {

		utils.LogError("habit_get_all_failed", "user_id", userID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to load habits")
		return
	}

	// Для удобства фронта — добавляем логи в поле Completions (если используешь)
	for i := range habits {
		habits[i].Completions = habits[i].Logs
	}

	utils.Success(w, habits)
}

// CreateHabit — создать новую привычку
func CreateHabit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)

	var habit models.Habit
	if err := json.NewDecoder(r.Body).Decode(&habit); err != nil {
		utils.LogWarning("habit_create_invalid_json", "user_id", userID, "error", err)
		utils.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if habit.Name == "" {
		utils.Error(w, http.StatusBadRequest, "Habit name is required")
		return
	}

	habit.UserID = userID

	if err := config.DB.Create(&habit).Error; err != nil {
		utils.LogError("habit_create_db_error", "user_id", userID, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to create habit")
		return
	}

	utils.ActionLog(userID, "user", "create_habit", "Created habit: "+habit.Name)
	utils.Success(w, habit)
}

// UpdateHabit — обновить привычку (название, частота и т.д.)
func UpdateHabit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var habit models.Habit
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&habit).Error; err != nil {
		utils.LogWarning("habit_update_not_found", "habit_id", id, "user_id", userID)
		utils.Error(w, http.StatusNotFound, "Habit not found")
		return
	}

	var input map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Запрещаем менять user_id
	delete(input, "user_id")
	delete(input, "id")

	if err := config.DB.Model(&habit).Updates(input).Error; err != nil {
		utils.LogError("habit_update_db_error", "habit_id", id, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to update habit")
		return
	}

	// Перезагружаем, чтобы вернуть актуальные данные
	config.DB.Preload("Logs").First(&habit, id)

	oldName := habit.Name // если имя изменилось — логируем
	if name, ok := input["name"].(string); ok && name != oldName {
		utils.ActionLog(userID, "user", "update_habit", "Renamed habit from '"+oldName+"' → '"+name+"'")
	} else {
		utils.ActionLog(userID, "user", "update_habit", "Updated habit ID: "+params["id"])
	}

	utils.Success(w, habit)
}

// DeleteHabit — удалить привычку
func DeleteHabit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var habit models.Habit
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&habit).Error; err != nil {
		utils.LogWarning("habit_delete_not_found", "habit_id", id, "user_id", userID)
		utils.Error(w, http.StatusNotFound, "Habit not found")
		return
	}

	habitName := habit.Name
	if err := config.DB.Delete(&habit).Error; err != nil {
		utils.LogError("habit_delete_db_error", "habit_id", id, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to delete habit")
		return
	}

	utils.ActionLog(userID, "user", "delete_habit", "Deleted habit: "+habitName+" (ID: "+params["id"]+")")
	w.WriteHeader(http.StatusNoContent)
}

// MarkHabitComplete — отметить выполнение за дату
func MarkHabitComplete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(uint)
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var habit models.Habit
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&habit).Error; err != nil {
		utils.LogWarning("habit_mark_not_found", "habit_id", id, "user_id", userID)
		utils.Error(w, http.StatusNotFound, "Habit not found")
		return
	}

	var req struct {
		Date string `json:"date" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Date == "" {
		utils.Error(w, http.StatusBadRequest, "Valid 'date' field is required")
		return
	}

	// Проверяем, не отмечено ли уже
	var existing models.HabitLog
	if err := config.DB.
		Where("habit_id = ? AND date = ?", habit.ID, req.Date).
		First(&existing).Error; err == nil {
		// Уже отмечено — просто возвращаем
		utils.Success(w, existing)
		return
	}

	logEntry := models.HabitLog{
		HabitID: habit.ID,
		Date:    req.Date,
		Done:    true,
	}

	if err := config.DB.Create(&logEntry).Error; err != nil {
		utils.LogError("habit_log_create_failed", "habit_id", id, "error", err)
		utils.Error(w, http.StatusInternalServerError, "Failed to mark habit")
		return
	}

	utils.ActionLog(userID, "user", "mark_habit_complete",
		"Marked habit '"+habit.Name+"' as complete on "+req.Date)

	utils.Success(w, logEntry)
}
