package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URL struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	OriginalURL string    `gorm:"not null" json:"url"`
	ShortCode   string    `gorm:"uniqueIndex;not null" json:"shortCode"`
	AccessCount int       `gorm:"default:0" json:"accessCount"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (url *URL) BeforeCreate(tx *gorm.DB) (err error) {
	url.ID = uuid.New()
	url.CreatedAt = time.Now()
	url.UpdatedAt = time.Now()
	return
}

func (url *URL) BeforeUpdate(tx *gorm.DB) (err error) {
	url.UpdatedAt = time.Now()
	return
}