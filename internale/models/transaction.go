package models

import (
	"time"
	"github.com/google/uuid"
)

// Transaction represents the transaction table
type Transaction struct {
	IDTransaction    string     `gorm:"column:id_transaction;type:varchar(13);primaryKey" json:"id_transaction"`
	TypeTransaction  string     `gorm:"column:type_transaction;type:varchar(30)" json:"type_transaction"`
	PaymentMethod    string     `gorm:"column:payment_method;type:varchar(20)" json:"payment_method"`
	Currency         string     `gorm:"column:currency;type:varchar(3);default:MAD" json:"currency"`
	Timestamp        time.Time  `gorm:"column:timestamp;type:timestamp;default:CURRENT_TIMESTAMP" json:"timestamp"`
	Meta             string     `gorm:"column:meta;type:text" json:"meta"`
	IDManager        *uuid.UUID `gorm:"column:id_manager;type:uuid" json:"id_manager"`
	IDUser           uuid.UUID  `gorm:"column:id_user;type:uuid;not null" json:"id_user"`

	// Relationships
	Manager  *Manager  `gorm:"foreignKey:IDManager;references:IDManager" json:"manager,omitempty"`
	User     User      `gorm:"foreignKey:IDUser;references:IDUser" json:"user,omitempty"`
	Rents    []Rent    `gorm:"foreignKey:IDTransaction"`
	Penalties []Penalty `gorm:"foreignKey:IDTransaction"`
}

func (Transaction) TableName() string {
	return "transaction"
}