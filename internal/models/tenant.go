package models

import (
	"gorm.io/gorm"
)

type Tenant struct {
	gorm.Model
	Name      string `gorm:"not null" json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	IDCard    string `gorm:"unique" json:"id_card"`
	RoomID    uint   `json:"room_id"`
	Room      *Room  `gorm:"foreignKey:RoomID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"room,omitempty"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `gorm:"default:active" json:"status"`
}
