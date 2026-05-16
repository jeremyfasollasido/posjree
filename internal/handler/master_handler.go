package handler

import (
	"net/http"
	"posjree/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MasterHandler struct {
	masterService *service.MasterService
	DB            *gorm.DB
}

func NewMasterHandler(masterService *service.MasterService) *MasterHandler {
	return &MasterHandler{masterService: masterService}
}

func (h *MasterHandler) GetBusinessTypes(c *gin.Context) {
	searchQuery := c.Query("q")

	businessTypes, err := h.masterService.GetBusinessTypes(searchQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   businessTypes,
	})
}

func (h *MasterHandler) SearchLocations(c *gin.Context) {
	query := c.Query("q")
	locations, err := h.masterService.SearchLocations(query)

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required"})
		return
	} else if len(query) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' must be at least 3 characters"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   locations,
	})
}
