package service

import (
	"fmt"

	"advert-query/internal/models"
)

// SearchQueryBuilder builds OpenSearch request bodies.
type SearchQueryBuilder struct {
	Params      *models.ListParams
	Filters     []map[string]interface{}
	Must        []map[string]interface{}
	SearchAfter []interface{}
}

func NewSearchQueryBuilder(params *models.ListParams, searchAfter []interface{}) *SearchQueryBuilder {
	return &SearchQueryBuilder{
		Params:      params,
		Filters:     []map[string]interface{}{},
		Must:        []map[string]interface{}{},
		SearchAfter: searchAfter,
	}
}

func (b *SearchQueryBuilder) WithPrice() *SearchQueryBuilder {
	if b.Params.MinPrice != nil || b.Params.MaxPrice != nil {
		rangeFilter := map[string]interface{}{}
		if b.Params.MinPrice != nil {
			rangeFilter["gte"] = *b.Params.MinPrice
		}
		if b.Params.MaxPrice != nil {
			rangeFilter["lte"] = *b.Params.MaxPrice
		}
		b.Filters = append(b.Filters, map[string]interface{}{
			"range": map[string]interface{}{
				"price": rangeFilter,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithGender() *SearchQueryBuilder {
	if len(b.Params.Gender) > 0 {
		b.Filters = append(b.Filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"gender": b.Params.Gender,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithBrand() *SearchQueryBuilder {
	if len(b.Params.BrandID) > 0 {
		b.Filters = append(b.Filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"brand.id": b.Params.BrandID,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithCategories() *SearchQueryBuilder {
	if len(b.Params.Category) > 0 {
		b.Filters = append(b.Filters, map[string]interface{}{
			"nested": map[string]interface{}{
				"path": "categories",
				"query": map[string]interface{}{
					"terms": map[string]interface{}{
						"categories.id": b.Params.Category,
					},
				},
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithGeo() *SearchQueryBuilder {
	if b.Params.Lat != nil && b.Params.Lon != nil && b.Params.RadiusMeters != nil {
		b.Filters = append(b.Filters, map[string]interface{}{
			"geo_distance": map[string]interface{}{
				"distance": fmt.Sprintf("%dm", *b.Params.RadiusMeters),
				"address.location": map[string]interface{}{
					"lat": *b.Params.Lat,
					"lon": *b.Params.Lon,
				},
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithSize() *SearchQueryBuilder {
	if len(b.Params.SizeLetter) > 0 {
		b.Filters = append(b.Filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"size_letter": b.Params.SizeLetter,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithTextSearch() *SearchQueryBuilder {
	if b.Params.Q != nil && *b.Params.Q != "" {
		b.Must = append(b.Must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  *b.Params.Q,
				"fields": []string{"title", "description", "image_meta"},
				"type":   "best_fields",
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithVector(embedding []float32, hasQuery bool, k int) *SearchQueryBuilder {
	if !hasQuery {
		b.Must = append(b.Must, map[string]interface{}{
			"match_all": map[string]interface{}{},
		})
		return b
	}

	if len(embedding) > 0 {
		b.Must = append(b.Must, map[string]interface{}{
			"knn": map[string]interface{}{
				"search_embedding": map[string]interface{}{
					"vector": embedding,
					"k":      k,
				},
			},
		})
	} else {
		// Fallback to text search when vector search is enabled but no embedding is available
		// (e.g. postprocessor runs with EMBEDDINGS_ENABLED=false).
		b.Must = append(b.Must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  *b.Params.Q,
				"fields": []string{"title", "description", "image_meta"},
				"type":   "best_fields",
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithCondition() *SearchQueryBuilder {
	if len(b.Params.Condition) > 0 {
		b.Filters = append(b.Filters, map[string]interface{}{
			"terms": map[string]interface{}{
				"condition": b.Params.Condition,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) WithSizeNum() *SearchQueryBuilder {
	if b.Params.SizeNumberMin != nil || b.Params.SizeNumberMax != nil {
		rangeFilter := map[string]interface{}{}
		if b.Params.SizeNumberMin != nil {
			rangeFilter["gte"] = *b.Params.SizeNumberMin
		}
		if b.Params.SizeNumberMax != nil {
			rangeFilter["lte"] = *b.Params.SizeNumberMax
		}
		b.Filters = append(b.Filters, map[string]interface{}{
			"range": map[string]interface{}{
				"size_number": rangeFilter,
			},
		})
	}
	return b
}

func (b *SearchQueryBuilder) Build() map[string]interface{} {
	body := map[string]interface{}{
		"size": b.Params.GetSize(),
		"sort": []map[string]interface{}{
			{"_score": "desc"},
			{"id": "desc"},
		},
		"_source": map[string]interface{}{
			"excludes": []string{"search_embedding"},
		},
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"filter": b.Filters,
				"must":   b.Must,
			},
		},
	}

	if len(b.SearchAfter) > 0 {
		body["search_after"] = b.SearchAfter
	}

	return body
}
