package domain

import "time"

type Task struct {
	ID     int    `gorm:"primaryKey" json:"id"`
	Task   string `json:"task"`
	IsDone bool   `json:"isDone"`
	UserID int    `json:"userId"`

	CreatedAt time.Time `json:"created_at"`
}
