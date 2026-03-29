package handlers

import (
	"net/http"
	"rumah-kost/internal/services"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	service *services.PaymentService
}

func NewPaymentHandler(service *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// RecordPayment menerima request pembayaran
func (h *PaymentHandler) RecordPayment(c *gin.Context) {
	var req struct {
		BillID    uint    `json:"bill_id"`
		Amount    float64 `json:"amount"`
		Method    string  `json:"method"`
		ProofFile string  `json:"proof_file"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.BillID == 0 || req.Amount <= 0 || req.Method == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bill_id, amount, method required"})
		return
	}
	payment, err := h.service.RecordPayment(req.BillID, req.Amount, req.Method, req.ProofFile)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, payment)
}
