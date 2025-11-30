package model

import (
	"time"

	"github.com/jinzhu/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
}

type QSLRecord struct {
	ID          uint       `gorm:"primary_key" json:"id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `sql:"index" json:"deleted_at,omitempty"`
	UserID      uint       `json:"user_id"`
	CallSign    string     `gorm:"not null" json:"call_sign"`
	Date        time.Time  `json:"date"`
	Frequency   float64    `json:"frequency"`
	Mode        string     `json:"mode"`
	RSTSent     string     `json:"rst_sent"`
	RSTReceived string     `json:"rst_received"`
	Notes       string     `json:"notes"`
}

// RefreshToken represents the refresh token stored for a user
// One-to-one relationship with User (one user has one refresh token at a time)
type RefreshToken struct {
	gorm.Model
	UserID    uint      `gorm:"unique;not null" json:"user_id"`
	Token     string    `gorm:"unique;not null" json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}
