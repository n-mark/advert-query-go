package config

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

	type Config struct {
	Port               string
	OpenSearchURL      string
	OpenSearchIndex    string
	OpenSearchUser     string
	OpenSearchPassword string

	OpenRouterKey          string
	OpenRouterEmbeddingURL string
	EmbeddingModel         string
	EmbeddingDimensions    int
	KNNK                   int
	VectorSearchEnabled    bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                   getEnv("PORT", "6666"),
		OpenSearchURL:          os.Getenv("OPENSEARCH_ADDRESS"),
		OpenSearchIndex:        os.Getenv("OPENSEARCH_INDEX"),
		OpenSearchUser:         os.Getenv("OPENSEARCH_USER"),
		OpenSearchPassword:     os.Getenv("OPENSEARCH_PASSWORD"),
		OpenRouterKey:          os.Getenv("OPENROUTER_KEY"),
		OpenRouterEmbeddingURL: os.Getenv("OPENROUTER_EMBEDDING_URL"),
		EmbeddingModel:         os.Getenv("EMBEDDING_MODEL"),
		EmbeddingDimensions:    getEnvInt("EMBEDDING_DIMENSIONS", 1024),
		KNNK:                   getEnvInt("KNN_K", 100),
		VectorSearchEnabled:    getEnvBool("VECTOR_SEARCH_ENABLED", true),
	}

	if cfg.OpenSearchURL == "" {
		return nil, fmt.Errorf("OPENSEARCH_ADDRESS is required")
	}
	if cfg.OpenSearchIndex == "" {
		return nil, fmt.Errorf("OPENSEARCH_INDEX is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func NewHTTPClient() *http.Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &http.Client{Transport: tr}
}
