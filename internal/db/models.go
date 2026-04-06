package db

import "gorm.io/gorm"

type Category struct {
	gorm.Model        // Adds ID, CreatedAt, UpdatedAt
	Name       string `gorm:"unique;not null"`
	Tasks      []Task // The "Has Many" relationship
}

type Task struct {
	gorm.Model
	Title      string `gorm:"not null"`
	IsDone     bool   `gorm:"default:false"`
	CategoryID uint   // The Foreign Key
}
