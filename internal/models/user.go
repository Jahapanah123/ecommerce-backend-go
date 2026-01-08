package models

import "time"

type User struct {
	ID           int    `db:"id"`
	Email        string `db:"email"`
	PasswordHash string
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
}
