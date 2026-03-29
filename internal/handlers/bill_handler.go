package handlers

import (
	"net/http"
	"rumah-kost/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

// BillHandler menangani request HTTP untuk tagihan
type BillHandler struct {
	service *services.BillService
}

func NewBillHandler(service *services.BillService) *BillHandler {
	return &BillHandler{service: service}
}

// GetAllBills menampilkan semua tagihan
func (h *BillHandler) GetAllBills(c *gin.Context) {
	bills, err := h.service.GetAllBills()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bills)
}

// GetBillByID menampilkan detail tagihan
func (h *BillHandler) GetBillByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bill id"})
		return
	}
	bill, err := h.service.GetBillByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bill not found"})
		return
	}
	c.JSON(http.StatusOK, bill)
}

// GenerateMonthlyBills menerima parameter month dalam query, misal ?month=2026-03
// Memanggil service untuk membuat tagihan bulanan
func (h *BillHandler) GenerateMonthlyBills(c *gin.Context) {
	month := c.Query("month")
	if month == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "month is required (format YYYY-MM)"})
		return
	}
	bills, err := h.service.GenerateMonthlyBills(month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Bills generated successfully",
		"count":   len(bills),
		"bills":   bills,
	})
}
