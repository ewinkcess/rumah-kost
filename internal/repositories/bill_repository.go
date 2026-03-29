package repositories

import (
	"errors"
	"rumah-kost/internal/models"

	"gorm.io/gorm"
)

// BillRepository bertanggung jawab atas operasi database untuk tagihan
type BillRepository struct {
	db *gorm.DB
}

func NewBillRepository(db *gorm.DB) *BillRepository {
	return &BillRepository{db: db}
}

// GetAll mengambil semua tagihan dengan preload data tenant
func (r *BillRepository) GetAll() ([]models.Bill, error) {
	var bills []models.Bill
	err := r.db.Preload("Tenant").Find(&bills).Error
	return bills, err
}

// GetByID mengambil satu tagihan berdasarkan ID dengan preload tenant
func (r *BillRepository) GetByID(id uint) (*models.Bill, error) {
	var bill models.Bill
	err := r.db.Preload("Tenant").First(&bill, id).Error
	if err != nil {
		return nil, err
	}
	return &bill, nil
}

// Create menyimpan tagihan baru
func (r *BillRepository) Create(bill *models.Bill) error {
	return r.db.Create(bill).Error
}

// Update memperbarui data tagihan (misal status)
func (r *BillRepository) Update(bill *models.Bill) error {
	return r.db.Save(bill).Error
}

// Delete menghapus tagihan (soft delete)
func (r *BillRepository) Delete(id uint) error {
	return r.db.Delete(&models.Bill{}, id).Error
}

// GetByTenantAndPeriod mengambil tagihan berdasarkan tenant dan periode (cek duplikat)
// Jika tidak ditemukan, mengembalikan (nil, nil) tanpa error
func (r *BillRepository) GetByTenantAndPeriod(tenantID uint, period string) (*models.Bill, error) {
	var bill models.Bill
	err := r.db.Where("tenant_id = ? AND period = ?", tenantID, period).First(&bill).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // tidak ditemukan, bukan error
		}
		return nil, err
	}
	return &bill, nil
}

// Hapus method GetUnpaidByTenantAndPeriod karena tidak digunakan dan syntax error
