package services

import (
	"errors"
	"rumah-kost/internal/models"
	"rumah-kost/internal/repositories"
)

type RoomService struct {
	repo *repositories.RoomRepository
}

// NewRoomService membuat instance service
func NewRoomService(repo *repositories.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

// GetAllService mengambil semua kamar
func (s *RoomService) GetAllRooms() ([]models.Room, error) {
	return s.repo.GetAll()
}

// GetRoomByID mengambil kamar berdasarkan ID
func (s *RoomService) GetRoomByID(id uint) (*models.Room, error) {
	return s.repo.GetByID(id)
}

// CreateRoom membuat kamar baru
func (s *RoomService) CreateRoom(room *models.Room) error {
	if room.RoomNumber == "" {
		return errors.New("room number cannot be empaty")
	}
	return s.repo.Create(room)
}

// UpdateRoom memperbaharui kamar
func (s *RoomService) UpdateRoom(room *models.Room) error {
	// Pastikan ID ada
	if room.ID == 0 {
		return errors.New("room ID is required")
	}
	return s.repo.Update(room)
}

// DeleteRoom menghapus kamar
func (s *RoomService) DeleteRoom(id uint) error {
	return s.repo.Delete(id)
}
