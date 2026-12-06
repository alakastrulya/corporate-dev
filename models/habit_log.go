package models

import (
	"time"

	"gorm.io/gorm"
)

type HabitLog struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	HabitID uint   `json:"habit_id"`
	Date    string `json:"date"`
	Done    bool   `json:"done"`
}
