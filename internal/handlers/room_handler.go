package handlers

import (
	"net/http"
	"rumah-kost/internal/models"
	"rumah-kost/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	service *services.RoomService
}

func NewRoomHandler(service *services.RoomService) *RoomHandler {
	return &RoomHandler{service: service}
}

// GetAllRooms godoc
// @Summary      Daftar semua kamar
// @Tags         rooms
// @Success      200  {array}   models.Room
// @Router       /rooms [get]
func (h *RoomHandler) GetAllRooms(c *gin.Context) {
	rooms, err := h.service.GetAllRooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rooms)
}

// GetRoomByID godoc
// @Summary      Detail kamar
// @Tags         rooms
// @Param        id path int true "Room ID"
// @Success      200 {object} models.Room
// @Router       /rooms/{id} [get]

func (h *RoomHandler) GetRoomByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}
	room, err := h.service.GetRoomByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "room Not found"})
		return
	}
	c.JSON(http.StatusOK, room)
}

// CreateRoom godoc
// @Summary      Tambah kamar baru
// @Tags         rooms
// @Accept       json
// @Produce      json
// @Param        room  body      models.Room  true  "Data kamar"
// @Success      201   {object}  models.Room
// @Router       /rooms [post]
func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Panggil service untuk menyimpan ke database
	if err := h.service.CreateRoom(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Setelah tersimpan, room.ID akan terisi otomatis
	c.JSON(http.StatusCreated, room)
}

// UpdateRoom godoc
// @Summary      Update kamar
// @Tags         rooms
// @Accept       json
// @Produce      json
// @Param        id path int true "Room ID"
// @Param        room body models.Room true "Data kamar"
// @Success      200 {object}  models.Room
// @Router       /rooms/{id} [put]
func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	room.ID = uint(id)

	if err := h.service.UpdateRoom(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, room)
}

// DeleteRoom godoc
// @Summary      Hapus kamar
// @Tags         rooms
// @Param        id path int true "Room ID"
// @Success      204 {object} nil
// @Router       /rooms/{id} [delete]
func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	if err := h.service.DeleteRoom(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
