package services

import (
	"errors"
	"rumah-kost/internal/models"
	"rumah-kost/internal/repositories"
)

// TenantService berisi logika bisnis penghuni
type TenantService struct {
	repo     *repositories.TenantRepository
	roomRepo *repositories.RoomRepository // butuh untuk validasi kamar
}

// NewTenantService
func NewTenantService(repo *repositories.TenantRepository, roomRepo *repositories.RoomRepository) *TenantService {
	return &TenantService{
		repo:     repo,
		roomRepo: roomRepo,
	}
}

// GetAllTenants
func (s *TenantService) GetAllTenants() ([]models.Tenant, error) {
	return s.repo.GetAll()
}

// GetTenantByID
func (s *TenantService) GetTenantByID(id uint) (*models.Tenant, error) {
	return s.repo.GetByID(id)
}

// CreateTenant
func (s *TenantService) CreateTenant(tenant *models.Tenant) error {
	// Validasi: nama tidak boleh kosong
	if tenant.Name == "" {
		return errors.New("name is required")
	}
	// Validasi: room_id harus ada
	if tenant.RoomID == 0 {
		return errors.New("room_id is required")
	}
	// Cek apakah kamar dengan ID tersebut ada
	room, err := s.roomRepo.GetByID(tenant.RoomID)
	if err != nil {
		return errors.New("room not found")
	}
	// Cek apakah kamar sudah terisi penghuni aktif
	activeTenant, _ := s.repo.GetByRoomID(tenant.RoomID)
	if activeTenant != nil {
		return errors.New("room is already occupied by active tenant")
	}
	// Cek status kamar: pastikan available
	if room.Status != "available" {
		return errors.New("room is not available")
	}
	// Jika valid, update status kamar menjadi "occupied"
	room.Status = "occupied"
	if err := s.roomRepo.Update(room); err != nil {
		return err
	}
	// Set status tenant default active
	tenant.Status = "active"
	return s.repo.Create(tenant)
}

// UpdateTenant memperbarui data penghuni
func (s *TenantService) UpdateTenant(tenant *models.Tenant) error {
	// Pastikan tenant ada
	existing, err := s.repo.GetByID(tenant.ID)
	if err != nil {
		return errors.New("tenant not found")
	}
	// Jika room_id berubah, perlu validasi
	if existing.RoomID != tenant.RoomID {
		// Cek kamar baru
		newRoom, err := s.roomRepo.GetByID(tenant.RoomID)
		if err != nil {
			return errors.New("new room not found")
		}
		// Cek apakah kamar baru sudah terisi aktif (kecuali jika kamar tersebut adalah kamar lama)
		if newRoom.Status != "available" {
			return errors.New("new room is not available")
		}
		// Jika pindah kamar, update status kamar lama menjadi available
		oldRoom, _ := s.roomRepo.GetByID(existing.RoomID)
		if oldRoom != nil {
			oldRoom.Status = "available"
			s.roomRepo.Update(oldRoom)
		}
		// Update status kamar baru menjadi occupied
		newRoom.Status = "occupied"
		s.roomRepo.Update(newRoom)
	}
	return s.repo.Update(tenant)
}

// DeleteTenant menghapus penghuni (soft delete) dan mengembalikan status kamar
func (s *TenantService) DeleteTenant(id uint) error {
	// Cari tenant
	tenant, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("tenant not found")
	}
	// Update status kamar menjadi available
	room, _ := s.roomRepo.GetByID(tenant.RoomID)
	if room != nil {
		room.Status = "available"
		s.roomRepo.Update(room)
	}
	return s.repo.Delete(id)
}
