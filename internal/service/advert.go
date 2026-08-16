package service

import (
	"context"
	"fmt"

	"advert-query/internal/models"
	"advert-query/internal/repository"
)

// AdvertRepository defines the storage operations required by the service.
type AdvertRepository interface {
	Search(ctx context.Context, body map[string]interface{}) (*models.OsResponse[models.AdvertDto], error)
	SearchByID(ctx context.Context, id string) (*models.AdvertDtoDetails, error)
}

// AdvertService contains business logic for adverts.
type AdvertService struct {
	repo                AdvertRepository
	embedder            *Embedder
	knnK                int
	vectorSearchEnabled bool
}

func NewAdvertService(repo AdvertRepository, embedder *Embedder, knnK int, vectorSearchEnabled bool) *AdvertService {
	if knnK <= 0 {
		knnK = 100
	}
	return &AdvertService{
		repo:                repo,
		embedder:            embedder,
		knnK:                knnK,
		vectorSearchEnabled: vectorSearchEnabled,
	}
}

func (s *AdvertService) List(ctx context.Context, params models.ListParams) (*models.CursorResponse[models.AdvertDto], error) {
	var searchAfter []interface{}
	if params.Cursor != nil {
		sa, err := repository.DecodeCursor(*params.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor")
		}
		searchAfter = sa
	}

	builder := NewSearchQueryBuilder(&params, searchAfter).
		WithPrice().
		WithSize().
		WithGender().
		WithBrand().
		WithSizeNum().
		WithCategories().
		WithCondition().
		WithGeo().
		WithTextSearch()

	hasQuery := params.Q != nil && *params.Q != ""
	var embedding []float32
	if hasQuery && s.vectorSearchEnabled {
		emb, err := s.embedder.EmbedText(*params.Q)
		if err == nil {
			embedding = emb
		}
		// If embedding fails or vector search is disabled, fall back to text search only.
	}
	builder.WithVector(embedding, hasQuery, s.knnK)

	body := builder.Build()

	osResp, err := s.repo.Search(ctx, body)
	if err != nil {
		return nil, err
	}

	var nextCursor *string
	if len(osResp.Hits.Hits) > 0 {
		last := osResp.Hits.Hits[len(osResp.Hits.Hits)-1]
		if len(last.Sort) > 0 {
			encoded := repository.EncodeCursor(last.Sort)
			nextCursor = &encoded
		}
	}

	items := make([]models.AdvertDto, len(osResp.Hits.Hits))
	for i, hit := range osResp.Hits.Hits {
		items[i] = hit.Source
	}

	return &models.CursorResponse[models.AdvertDto]{
		Items:      items,
		NextCursor: nextCursor,
	}, nil
}

func (s *AdvertService) GetByID(ctx context.Context, id string) (*models.AdvertDtoDetails, error) {
	return s.repo.SearchByID(ctx, id)
}
