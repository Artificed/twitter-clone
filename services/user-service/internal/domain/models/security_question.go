package models

import "time"

type SecurityQuestion struct {
	ID        string
	UserID    string
	Question  string
	Answer    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
