package models

import (
	"time"
	"github.com/google/uuid"
)

// Manager represents the manager table
type Manager struct {
	IDManager    uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id_manager"`
	FullName     string    `gorm:"column:full_name;type:varchar(100)" json:"full_name"`
	Birthday     time.Time `gorm:"column:birthday;type:date" json:"birthday"`
	Email        string    `gorm:"column:email;type:varchar(150);unique" json:"email"`
	Phone        string    `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Login        string    `gorm:"column:login;type:varchar(50);unique" json:"login"`
	PasswordHash string    `gorm:"column:password_hash;type:text" json:"-"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`

	// Relationships
	Books        []Book        `gorm:"foreignKey:IDManager"`
	Copies       []Copy        `gorm:"foreignKey:IDManager"`
	Users        []User        `gorm:"foreignKey:IDManager"`
	Transactions []Transaction `gorm:"foreignKey:IDManager"`
}

func (Manager) TableName() string {
	return "manager"
}