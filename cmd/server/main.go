package main

import (
	"log"

	"advert-query/internal/config"
	"advert-query/internal/handlers"
	"advert-query/internal/prometheus"
	"advert-query/internal/repository"
	"advert-query/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	client := config.NewHTTPClient()

	opensearchRepo := repository.NewOpenSearchClient(
		client,
		cfg.OpenSearchURL,
		cfg.OpenSearchIndex,
		cfg.OpenSearchUser,
		cfg.OpenSearchPassword,
	)

	embedder := service.NewEmbedder(client, cfg.EmbeddingDimensions)
	advertService := service.NewAdvertService(opensearchRepo, embedder, cfg.KNNK, cfg.VectorSearchEnabled)
	advertHandler := handlers.NewAdvertHandler(advertService)

	r := gin.Default()
	r.Use(prometheus.MetricsMiddleware())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	v1 := r.Group("/api/v1")
	v1.GET("/search", advertHandler.List)
	v1.GET("/search/:id", advertHandler.GetByID)

	log.Fatal(r.Run("0.0.0.0:" + cfg.Port))
}
