package handlers

import (
	"context"
	"net/http"

	"advert-query/internal/models"

	"github.com/gin-gonic/gin"
)

// AdvertService defines the methods handlers need from the service layer.
type AdvertService interface {
	List(ctx context.Context, params models.ListParams) (*models.CursorResponse[models.AdvertDto], error)
	GetByID(ctx context.Context, id string) (*models.AdvertDtoDetails, error)
}

// AdvertHandler holds HTTP handlers for adverts.
type AdvertHandler struct {
	service AdvertService
}

func NewAdvertHandler(service AdvertService) *AdvertHandler {
	return &AdvertHandler{service: service}
}

func (h *AdvertHandler) List(c *gin.Context) {
	var params models.ListParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.List(c.Request.Context(), params)
	if err != nil {
		if err.Error() == "invalid cursor" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AdvertHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	advert, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "advert with ID "+id+" not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, advert)
}
