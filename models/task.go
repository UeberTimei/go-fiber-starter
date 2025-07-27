package models

import (
	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	Title       string `validate:"required" json:"title" gorm:"type:varchar(255);not null"`
	Description string `json:"description" gorm:"type:text"`
	Completed   bool   `json:"completed" gorm:"default:false"`
}
