package repositories

import (
	"rumah-kost/internal/models"

	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

// GetAll mengambil semua pembayaran (dengan preload Bill dan Tenant)
func (r *PaymentRepository) GetAll() ([]models.Payment, error) {
	var payments []models.Payment
	err := r.db.Preload("Bill.Tenant").Find(&payments).Error
	return payments, err
}

// GetByID mengambil satu pembayaran
func (r *PaymentRepository) GetByID(id uint) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.Preload("Bill.Tenant").First(&payment, id).Error
	return &payment, err
}

// Create mencatat pembayaran
func (r *PaymentRepository) Create(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

// Update memperbarui pembayaran
func (r *PaymentRepository) Update(payment *models.Payment) error {
	return r.db.Save(payment).Error
}

// Delete menghapus pembayaran
func (r *PaymentRepository) Delete(id uint) error {
	return r.db.Delete(&models.Payment{}, id).Error
}
