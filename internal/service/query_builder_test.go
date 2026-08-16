package service

import (
	"testing"

	"advert-query/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestSearchQueryBuilder(t *testing.T) {
	size := 10
	minPrice := int64(100)
	maxPrice := int64(500)
	gender := "male"
	brand := "nike"
	category := "shoes"
	lat := 55.75
	lon := 37.62
	radius := uint32(1000)

	params := &models.ListParams{
		Size:         &size,
		MinPrice:     &minPrice,
		MaxPrice:     &maxPrice,
		Gender:       []string{gender},
		BrandID:      []string{brand},
		Category:     []string{category},
		Lat:          &lat,
		Lon:          &lon,
		RadiusMeters: &radius,
	}

	builder := NewSearchQueryBuilder(params, nil).
		WithPrice().
		WithSize().
		WithGender().
		WithBrand().
		WithSizeNum().
		WithCategories().
		WithCondition().
		WithGeo().
		WithTextSearch().
		WithVector(nil, false, 100)

	body := builder.Build()

	assert.Equal(t, 10, body["size"])

	query, ok := body["query"].(map[string]interface{})
	assert.True(t, ok)
	boolQuery, ok := query["bool"].(map[string]interface{})
	assert.True(t, ok)
	filters, ok := boolQuery["filter"].([]map[string]interface{})
	assert.True(t, ok)
	assert.Len(t, filters, 5)
}
