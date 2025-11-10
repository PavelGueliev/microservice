package domain

import (
	"time"
)

type User struct {
	ID       int    `gorm:"primaryKey" json:"id"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Tasks    []Task `json:"tasks"`

	CreatedAt time.Time `json:"created_at"`
}
