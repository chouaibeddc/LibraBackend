package models

import (
	"time"
	"github.com/google/uuid"
)

// User represents the user_ table
type User struct {
	IDUser       uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id_user"`
	FullName     string     `gorm:"column:full_name;type:varchar(100)" json:"full_name"`
	Birthday     time.Time  `gorm:"column:birthday;type:date" json:"birthday"`
	Email        string     `gorm:"column:email;type:varchar(150);unique" json:"email"`
	Phone        string     `gorm:"column:phone;type:varchar(20)" json:"phone"`
	PasswordHash string     `gorm:"column:password_hash;type:text" json:"-"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
	VerifiedAt   *time.Time `gorm:"column:verified_at;type:timestamp" json:"verified_at"`
	Status       string     `gorm:"column:status;type:varchar(20)" json:"status"`
	IDManager    *uuid.UUID `gorm:"column:id_manager;type:uuid" json:"id_manager"`

	// Relationships
	Manager      *Manager      `gorm:"foreignKey:IDManager;references:IDManager" json:"manager,omitempty"`
	Transactions []Transaction `gorm:"foreignKey:IDUser"`
	Rents        []Rent        `gorm:"foreignKey:IDUser"`
}

func (User) TableName() string {
	return "user_"
}