package main

import (
	"log"
	"rumah-kost/internal/config"
	"rumah-kost/internal/handlers"
	"rumah-kost/internal/models"
	"rumah-kost/internal/repositories"
	"rumah-kost/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load konfigurasi dari file .env
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// 2. Koneksi ke database
	config.ConnectDB(cfg)

	// 3. Auto migrate: buat tabel jika belum ada
	if err := config.DB.AutoMigrate(
		&models.Room{},
		&models.Tenant{},
		&models.Bill{},
		// &models.Payment{}, // aktifkan nanti saat payment siap
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// ==================== REPOSITORY ====================
	roomRepo := repositories.NewRoomRepository(config.DB)
	tenantRepo := repositories.NewTenantRepository(config.DB)
	billRepo := repositories.NewBillRepository(config.DB)
	// paymentRepo := repositories.NewPaymentRepository(config.DB)

	// ==================== SERVICE ====================
	roomService := services.NewRoomService(roomRepo)
	tenantService := services.NewTenantService(tenantRepo, roomRepo)
	billService := services.NewBillService(billRepo, tenantRepo, roomRepo)
	// paymentService := services.NewPaymentService(paymentRepo, billRepo)

	// ==================== HANDLER ====================
	roomHandler := handlers.NewRoomHandler(roomService)
	tenantHandler := handlers.NewTenantHandler(tenantService)
	billHandler := handlers.NewBillHandler(billService)
	// paymentHandler := handlers.NewPaymentHandler(paymentService)

	// ==================== ROUTER ====================
	r := gin.Default()

	// Route test
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Group routes: Rooms
	roomGroup := r.Group("/rooms")
	{
		roomGroup.GET("", roomHandler.GetAllRooms)
		roomGroup.GET("/:id", roomHandler.GetRoomByID)
		roomGroup.POST("", roomHandler.CreateRoom)
		roomGroup.PUT("/:id", roomHandler.UpdateRoom)
		roomGroup.DELETE("/:id", roomHandler.DeleteRoom)
	}

	// Group routes: Tenants
	tenantGroup := r.Group("/tenants")
	{
		tenantGroup.GET("", tenantHandler.GetAllTenants)
		tenantGroup.GET("/:id", tenantHandler.GetTenantByID)
		tenantGroup.POST("", tenantHandler.CreateTenant)
		tenantGroup.PUT("/:id", tenantHandler.UpdateTenant)
		tenantGroup.DELETE("/:id", tenantHandler.DeleteTenant)
	}

	// Group routes: Bills
	billGroup := r.Group("/bills")
	{
		billGroup.GET("", billHandler.GetAllBills)
		billGroup.GET("/:id", billHandler.GetBillByID)
		// Generate tagihan bulanan: POST /bills/generate?month=2026-03
		billGroup.POST("/generate", billHandler.GenerateMonthlyBills)
	}

	// ==================== SERVER ====================
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
