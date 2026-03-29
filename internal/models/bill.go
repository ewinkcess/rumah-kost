package models

import (
	"time"

	"gorm.io/gorm"
)

type Bill struct {
	gorm.Model
	TenantID    uint      `json:"tenant_id"`
	Tenant      *Tenant   `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	Period      string    `json:"period"`
	Amount      float64   `json:"amount"`
	DueDate     time.Time `json:"due_date"`
	Status      string    `gorm:"default:unpaid" json:"status"`
	Description string    ` json:"description"`
}
