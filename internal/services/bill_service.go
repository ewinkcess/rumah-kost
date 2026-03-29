package services

import (
	"rumah-kost/internal/models"
	"rumah-kost/internal/repositories"
	"time"
)

// BillService berisi logika bisnis untuk tagihan
type BillService struct {
	billRepo   *repositories.BillRepository
	tenantRepo *repositories.TenantRepository
	roomRepo   *repositories.RoomRepository
}

// NewBillService membuat instance BillService
func NewBillService(
	billRepo *repositories.BillRepository,
	tenantRepo *repositories.TenantRepository,
	roomRepo *repositories.RoomRepository,
) *BillService {
	return &BillService{
		billRepo:   billRepo,
		tenantRepo: tenantRepo,
		roomRepo:   roomRepo,
	}
}

// GetAllBills mengambil semua tagihan
func (s *BillService) GetAllBills() ([]models.Bill, error) {
	return s.billRepo.GetAll()
}

// GetBillByID mengambil tagihan berdasarkan ID
func (s *BillService) GetBillByID(id uint) (*models.Bill, error) {
	return s.billRepo.GetByID(id)
}

// GenerateMonthlyBills membuat tagihan untuk semua tenant aktif pada bulan tertentu
// Parameter month format "YYYY-MM" contoh "2026-03"
// Tagihan dibuat berdasarkan harga sewa kamar, jatuh tempo tanggal 10 bulan berikutnya
func (s *BillService) GenerateMonthlyBills(month string) ([]models.Bill, error) {
	// Ambil semua tenant dengan status active
	tenants, err := s.tenantRepo.GetAllActive()
	if err != nil {
		return nil, err
	}

	var createdBills []models.Bill
	for _, tenant := range tenants {
		// Cek apakah sudah ada tagihan untuk periode ini
		existing, _ := s.billRepo.GetByTenantAndPeriod(tenant.ID, month)
		if existing != nil {
			continue // sudah ada, lewati
		}

		// Ambil data kamar untuk mendapatkan harga sewa
		room, err := s.roomRepo.GetByID(tenant.RoomID)
		if err != nil {
			continue // jika kamar tidak ditemukan, lewati tenant ini
		}

		// Hitung amount (bisa ditambah biaya listrik/air nanti)
		amount := room.Price

		// Tentukan tanggal jatuh tempo: tanggal 10 bulan berikutnya
		// Contoh: month "2026-03" -> due date "2026-04-10"
		firstDay, err := time.Parse("2006-01-02", month+"-01")
		if err != nil {
			continue
		}
		dueDate := firstDay.AddDate(0, 1, 9) // +1 bulan +9 hari = tanggal 10 bulan depan

		bill := &models.Bill{
			TenantID: tenant.ID,
			Period:   month,
			Amount:   amount,
			DueDate:  dueDate,
			Status:   "pending", // status awal pending
		}

		if err := s.billRepo.Create(bill); err != nil {
			// Log error jika perlu, tapi lanjutkan ke tenant berikutnya
			continue
		}
		createdBills = append(createdBills, *bill)
	}
	return createdBills, nil
}

// Hapus method GenerateBillsForMonth (duplikasi) dan PayBill (pindah ke payment service)
