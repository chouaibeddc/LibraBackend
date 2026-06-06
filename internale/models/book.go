package models

import (
	"time"
	"github.com/google/uuid"
)

// Book represents the book table
type Book struct {
	IDBook       string    `gorm:"column:id_book;type:varchar(13);primaryKey" json:"id_book"`
	ISBN         string    `gorm:"column:isbn;type:varchar(13);unique" json:"isbn"`
	Title        string    `gorm:"column:title;type:varchar(255)" json:"title"`
	Category     string    `gorm:"column:category;type:varchar(50)" json:"category"`
	Author       string    `gorm:"column:author;type:varchar(100)" json:"author"`
	Publisher    string    `gorm:"column:publisher;type:varchar(100)" json:"publisher"`
	PublishYear  int       `gorm:"column:publish_year;type:int" json:"publish_year"`
	Edition      string    `gorm:"column:edition;type:varchar(20)" json:"edition"`
	Language     string    `gorm:"column:language;type:varchar(3)" json:"language"`
	AddedAt      time.Time `gorm:"column:added_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"added_at"`
	PricePerDay  float64   `gorm:"column:price_per_day;type:numeric" json:"price_per_day"`
	IDManager    uuid.UUID `gorm:"column:id_manager;type:uuid;not null" json:"id_manager"`

	// Relationships
	Manager Manager  `gorm:"foreignKey:IDManager;references:IDManager" json:"manager,omitempty"`
	Copies  []Copy   `gorm:"foreignKey:IDBook"`
}

func (Book) TableName() string {
	return "book"
}