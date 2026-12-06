// models/habit.go
package models

import (
	"time"

	"gorm.io/gorm"
)

type Habit struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	Frequency   string `json:"frequency" gorm:"default:'daily'"`
	Target      int    `json:"target" gorm:"default:1"`
	Category    string `json:"category"`

	UserID      uint       `json:"user_id"`
	Logs        []HabitLog `json:"logs,omitempty" gorm:"foreignKey:HabitID"`
	Completions []HabitLog `json:"completions,omitempty" gorm:"-"`
}

// Убираем BeforeSave — больше не нужен, используем только Name
