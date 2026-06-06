package models

import (
	"time"
	"github.com/google/uuid"
)

// Rent represents the rent table
type Rent struct {
	IDRent           string     `gorm:"column:id_rent;type:varchar(13);primaryKey" json:"id_rent"`
	DatetimeRent     time.Time  `gorm:"column:datetime_rent;type:timestamp;default:CURRENT_TIMESTAMP" json:"datetime_rent"`
	ReturnDatetime   *time.Time `gorm:"column:return_datetime;type:timestamp" json:"return_datetime"`
	ExpectedReturnDate time.Time `gorm:"column:expected_return_date;type:date" json:"expected_return_date"`
	AmountRent       float64    `gorm:"column:amount_rent;type:numeric" json:"amount_rent"`
	OutStatusRent    int        `gorm:"column:out_status_rent;type:int" json:"out_status_rent"`
	InStatusRent     int        `gorm:"column:in_status_rent;type:int" json:"in_status_rent"`
	NotesRent        string     `gorm:"column:notes_rent;type:text" json:"notes_rent"`
	IDTransaction    *string    `gorm:"column:id_transaction;type:varchar(13)" json:"id_transaction"`
	IDCopy           string     `gorm:"column:id_copy;type:varchar(13);not null" json:"id_copy"`
	IDUser           uuid.UUID  `gorm:"column:id_user;type:uuid;not null" json:"id_user"`

	// Relationships
	Transaction *Transaction `gorm:"foreignKey:IDTransaction;references:IDTransaction" json:"transaction,omitempty"`
	Copy        Copy         `gorm:"foreignKey:IDCopy;references:IDCopy" json:"copy,omitempty"`
	User        User         `gorm:"foreignKey:IDUser;references:IDUser" json:"user,omitempty"`
	Penalties   []Penalty    `gorm:"foreignKey:IDRent"`
}

func (Rent) TableName() string {
	return "rent"
}