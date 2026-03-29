package models

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	RoomNumber string         `gorm:"unique;not null" json:"room_number"`
	Floor      string         `json:"floor"`
	Type       string         `gorm:"default:standart" json:"type"`
	Price      float64        `gorm:"not null" json:"price"`
	Status     string         `gorm:"default:available" json:"status"`
	Facilities string         `json:"facilities"`
}
