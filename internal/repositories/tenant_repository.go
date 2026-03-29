package repositories

import (
	"rumah-kost/internal/models"

	"gorm.io/gorm"
)

type TenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

// GetAll
func (r *TenantRepository) GetAll() ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Preload("Room").Find(&tenants).Error
	return tenants, err
}

// GetByID
func (r *TenantRepository) GetByID(id uint) (*models.Tenant, error) {
	var tenant models.Tenant
	err := r.db.Preload("Room").First(&tenant, id).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

// GetAllActive
func (r *TenantRepository) GetAllActive() ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Where("status = ?", "active").Find(&tenants).Error
	return tenants, err
}

// Create
func (r *TenantRepository) Create(tenant *models.Tenant) error {
	return r.db.Create(tenant).Error
}

// Update
func (r *TenantRepository) Update(tenant *models.Tenant) error {
	return r.db.Save(tenant).Error
}

// Delete
func (r *TenantRepository) Delete(id uint) error {
	return r.db.Delete(&models.Tenant{}, id).Error
}

// GetRoomID
func (r *TenantRepository) GetByRoomID(roomID uint) (*models.Tenant, error) {
	var tenant models.Tenant
	err := r.db.Where("room_id = ? AND status = ?", roomID, "active").First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}
