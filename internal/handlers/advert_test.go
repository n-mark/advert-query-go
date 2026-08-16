package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"advert-query/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type mockAdvertService struct {
	listFunc    func(ctx context.Context, params models.ListParams) (*models.CursorResponse[models.AdvertDto], error)
	getByIDFunc func(ctx context.Context, id string) (*models.AdvertDtoDetails, error)
}

func (m *mockAdvertService) List(ctx context.Context, params models.ListParams) (*models.CursorResponse[models.AdvertDto], error) {
	return m.listFunc(ctx, params)
}

func (m *mockAdvertService) GetByID(ctx context.Context, id string) (*models.AdvertDtoDetails, error) {
	return m.getByIDFunc(ctx, id)
}

func TestAdvertHandlerList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockAdvertService{
		listFunc: func(ctx context.Context, params models.ListParams) (*models.CursorResponse[models.AdvertDto], error) {
			return &models.CursorResponse[models.AdvertDto]{
				Items: []models.AdvertDto{
					{ID: "1", Title: "Test", Price: 100, Gender: "unisex"},
				},
			}, nil
		},
	}

	handler := NewAdvertHandler(svc)

	r := gin.Default()
	r.GET("/list", handler.List)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/list?size=1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.CursorResponse[models.AdvertDto]
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Len(t, resp.Items, 1)
	assert.Equal(t, "1", resp.Items[0].ID)
}

func TestAdvertHandlerGetByIDNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &mockAdvertService{
		getByIDFunc: func(ctx context.Context, id string) (*models.AdvertDtoDetails, error) {
			return nil, errors.New("advert with ID 123 not found")
		},
	}

	handler := NewAdvertHandler(svc)

	r := gin.Default()
	r.GET("/:id", handler.GetByID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/123", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
