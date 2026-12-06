// utils/logger.go
package utils

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"midterm/config"
	"midterm/models"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	defaultLogger *slog.Logger
	once          sync.Once
)

// InitLogger — вызывается один раз в main.go
func InitLogger() {
	once.Do(func() {
		// Ротация логов
		lumber := &lumberjack.Logger{
			Filename:   "./logs/app.log",
			MaxSize:    10, // MB
			MaxBackups: 7,
			MaxAge:     7, // дней
			Compress:   true,
			LocalTime:  true,
		}

		// Пишем и в stdout (для docker), и в файл
		writer := io.MultiWriter(os.Stdout, lumber)

		// JSON-формат + источник (файл:строка)
		handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: true,
		})

		defaultLogger = slog.New(handler)
		slog.SetDefault(defaultLogger)
	})
}

// Logger возвращает глобальный логгер (если ещё не инициализирован — сделает это)
func Logger() *slog.Logger {
	if defaultLogger == nil {
		InitLogger()
	}
	return defaultLogger
}

// === Удобные методы (оставляем твои названия, но теперь они структурированные) ===
func LogInfo(message string, args ...any) {
	Logger().Info(message, args...)
}

func LogError(message string, args ...any) {
	Logger().Error(message, args...)
}

func LogWarning(message string, args ...any) {
	Logger().Warn(message, args...)
}

func LogDebug(message string, args ...any) {
	if os.Getenv("DEBUG") == "true" {
		Logger().Debug(message, args...)
	}
}

// === Аудит действий администратора (оставляем как было + добавляем в JSON-лог) ===
func AdminAction(userID uint, username string, action string, meta string) error {
	adminLog := models.AdminLog{
		UserID:    userID,
		Username:  username,
		Action:    action,
		Meta:      meta,
		Timestamp: time.Now(),
	}

	if err := config.DB.Create(&adminLog).Error; err != nil {
		LogError("failed to save admin action log", "error", err)
		return err
	}

	// Дублируем в структурированный лог
	Logger().Info("admin_action",
		"user_id", userID,
		"username", username,
		"action", action,
		"meta", meta,
	)
	return nil
}

// Твоя функция ActionLog — оставляем 100% как была, но теперь она ещё и в JSON пишет
func ActionLog(userID uint, username string, action string, details string) {
	message := fmt.Sprintf("User %s (ID: %d) - %s: %s", username, userID, action, details)
	LogInfo("user_action", "message", message)

	// Записываем и в БД, и в JSON-лог
	_ = AdminAction(userID, username, action, details)
}

// === Новые функции специально для авторизации ===
func LogLoginSuccess(userID uint, username, ip string) {
	Logger().Info("login_success",
		"event", "login",
		"status", "success",
		"user_id", userID,
		"username", username,
		"ip", ip,
	)
	_ = AdminAction(userID, username, "login", fmt.Sprintf("Successful login from IP: %s", ip))
}

func LogLoginFailure(username, ip, reason string) {
	Logger().Warn("login_failure",
		"event", "login",
		"status", "failure",
		"username", username,
		"ip", ip,
		"reason", reason,
	)
}

func LogLogout(userID uint, username, ip string) {
	Logger().Info("logout",
		"event", "logout",
		"user_id", userID,
		"username", username,
		"ip", ip,
	)
	_ = AdminAction(userID, username, "logout", fmt.Sprintf("Logout from IP: %s", ip))
}
