package models

import "time"

// Task represents a task in the TaskTracker system.
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`       // "todo", "in-progress" or "done"
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsDeleted   bool      `json:"isDeleted"`    // soft delete flag
}