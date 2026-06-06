package models

import (
	"time"
)

// Penalty represents the penalty table
type Penalty struct {
	IDPenalty       string     `gorm:"column:id_penalty;type:varchar(13);primaryKey" json:"id_penalty"`
	TypePenalty     string     `gorm:"column:type_penalty;type:varchar(20)" json:"type_penalty"`
	AmountPenalty   float64    `gorm:"column:amount_penalty;type:numeric" json:"amount_penalty"`
	NotesPenalty    string     `gorm:"column:notes_penalty;type:text" json:"notes_penalty"`
	TimestampPenalty time.Time `gorm:"column:timestamp_penalty;type:timestamp;default:CURRENT_TIMESTAMP" json:"timestamp_penalty"`
	StatusPenalty   string     `gorm:"column:status_penalty;type:varchar(20)" json:"status_penalty"`
	IDTransaction   *string    `gorm:"column:id_transaction;type:varchar(13)" json:"id_transaction"`
	IDRent          string     `gorm:"column:id_rent;type:varchar(13);not null" json:"id_rent"`

	// Relationships
	Transaction *Transaction `gorm:"foreignKey:IDTransaction;references:IDTransaction" json:"transaction,omitempty"`
	Rent        Rent         `gorm:"foreignKey:IDRent;references:IDRent" json:"rent,omitempty"`
}

func (Penalty) TableName() string {
	return "penalty"
}