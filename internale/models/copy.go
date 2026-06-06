package models

import (
	"time"
	"github.com/google/uuid"
)

// Copy represents the copy table
type Copy struct {
	IDCopy     string    `gorm:"column:id_copy;type:varchar(13);primaryKey" json:"id_copy"`
	Status     string    `gorm:"column:status;type:varchar(20)" json:"status"`
	AddedAt    time.Time `gorm:"column:added_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"added_at"`
	Location   string    `gorm:"column:location;type:varchar(100)" json:"location"`
	IDBook     string    `gorm:"column:id_book;type:varchar(13);not null" json:"id_book"`
	IDManager  uuid.UUID `gorm:"column:id_manager;type:uuid;not null" json:"id_manager"`

	// Relationships
	Book    Book    `gorm:"foreignKey:IDBook;references:IDBook" json:"book,omitempty"`
	Manager Manager `gorm:"foreignKey:IDManager;references:IDManager" json:"manager,omitempty"`
	Rents   []Rent  `gorm:"foreignKey:IDCopy"`
}

func (Copy) TableName() string {
	return "copy"
}