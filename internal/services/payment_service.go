package services

import (
	"errors"
	"rumah-kost/internal/models"
	"rumah-kost/internal/repositories"
	"time"
)

type PaymentService struct {
	paymentRepo *repositories.PaymentRepository
	billRepo    *repositories.BillRepository
}

func NewPaymentService(paymentRepo *repositories.PaymentRepository, billRepo *repositories.BillRepository) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		billRepo:    billRepo,
	}
}

// RecordPayment mencatat pembayaran dan update status tagihan jika lunas
func (s *PaymentService) RecordPayment(billID uint, amount float64, method string, proofFile string) (*models.Payment, error) {
	// Ambil tagihan
	bill, err := s.billRepo.GetByID(billID)
	if err != nil {
		return nil, errors.New("bill not found")
	}
	if bill.Status == "paid" {
		return nil, errors.New("bill already paid")
	}

	// (Hapus deklarasi totalPaid yang tidak digunakan)

	if amount < bill.Amount {
		// pembayaran sebagian, tidak update status
	} else {
		// lunas
		bill.Status = "paid"
		if err := s.billRepo.Update(bill); err != nil {
			return nil, err
		}
	}

	// Simpan pembayaran
	payment := models.Payment{
		BillID:      billID,
		Amount:      amount,
		PaymentDate: time.Now().UTC(),
		Method:      method,
		ProofFile:   proofFile,
	}
	if err := s.paymentRepo.Create(&payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
