package models

import (
	"time"

	"gorm.io/gorm"
)

// Payment mencatat pembayaran yang dilakukan oleh tenant untuk suatu tagihan
type Payment struct {
	gorm.Model
	BillID      uint      `json:"bill_id"`                                 // ID tagihan yang dibayar
	Bill        *Bill     `gorm:"foreignKey:BillID" json:"bill,omitempty"` // Relasi ke tagihan (pointer)
	Amount      float64   `json:"amount"`                                  // Jumlah yang dibayar
	PaymentDate time.Time `json:"payment_date"`                            // Tanggal pembayaran
	Method      string    `json:"method"`                                  // Metode: transfer, tunai, dll
	ProofFile   string    `json:"proof_file,omitempty"`                    // Bukti pembayaran (opsional)
	Notes       string    `json:"notes,omitempty"`                         // Catatan tambahan
}
